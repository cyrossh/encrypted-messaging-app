package handlers

import (
	"chat-app/internal/crypto"
	"chat-app/internal/database"
	"chat-app/internal/models"
	"crypto/ed25519"
	"database/sql"
	"encoding/base64"
	"fmt"
	"html"
	"html/template"
	"io"
	"math/rand"
	"net/http"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

func getUser(r *http.Request) (*models.User, error) {
	c, err := r.Cookie("user_id")
	if err != nil {
		return nil, err
	}
	uid, _ := strconv.ParseInt(c.Value, 10, 64)

	u := &models.User{}
	err = database.DB.QueryRow("SELECT id, username, customer_number, contact_id, pub_key_ed, priv_key_ed, pub_key_x, priv_key_x, theme, COALESCE(display_name, ''), COALESCE(profile_picture, '') FROM users WHERE id = ?", uid).
		Scan(&u.ID, &u.Username, &u.CustomerNumber, &u.ContactID, &u.PubKeyEd, &u.PrivKeyEd, &u.PubKeyX, &u.PrivKeyX, &u.Theme, &u.DisplayName, &u.ProfilePicture)
	return u, err
}

func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		username := r.FormValue("username")

		pubEd, privEd, pubX, privX, err := crypto.GenerateKeys()
		if err != nil {
			http.Error(w, "Crypto error", 500)
			return
		}

		custNum := uuid.New().String()
		rand.Seed(time.Now().UnixNano())
		contactID := fmt.Sprintf("%s#%d", username, rand.Intn(9000)+1000)

		_, err = database.DB.Exec("INSERT INTO users (username, customer_number, contact_id, pub_key_ed, priv_key_ed, pub_key_x, priv_key_x, display_name) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			username, custNum, contactID, pubEd, privEd, pubX, privX, username)

		if err != nil {
			http.Error(w, "DB Error: "+err.Error(), 500)
			return
		}

		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<!DOCTYPE html><html><head><title>Registered</title><style>body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,Helvetica,Arial,sans-serif;background:linear-gradient(135deg, #0f0c29, #302b63, #24243e);display:flex;justify-content:center;align-items:center;height:100vh;margin:0;color:#fff}.card{background:rgba(255,255,255,0.05);backdrop-filter:blur(16px);-webkit-backdrop-filter:blur(16px);padding:2rem;border-radius:16px;box-shadow:0 8px 32px 0 rgba(0,0,0,0.37);max-width:400px;width:100%%;text-align:center;border:1px solid rgba(255,255,255,0.1)}h2{color:#fff;margin-top:0;text-shadow:0 2px 4px rgba(0,0,0,0.3)}.info{background:rgba(0,0,0,0.2);padding:1rem;border-radius:8px;margin:1rem 0;text-align:left;word-break:break-all;font-family:monospace;font-size:0.9rem;color:#00a884;border:1px solid rgba(255,255,255,0.1)}a{display:inline-block;margin-top:1rem;text-decoration:none;background:linear-gradient(90deg, #00a884, #008f6f);color:white;padding:0.75rem 1.5rem;border-radius:8px;font-weight:bold;transition:transform 0.2s,box-shadow 0.2s;box-shadow:0 4px 15px rgba(0,168,132,0.3)}a:hover{transform:translateY(-2px);box-shadow:0 6px 20px rgba(0,168,132,0.4)}</style></head><body><div class="card"><h2>Registration Successful!</h2><p>Please save your credentials securely.</p><div class="info"><strong>Customer Number:</strong><br>%s<br><br><strong>Contact ID:</strong><br>%s</div><a href='/login'>Go to Login</a></div></body></html>`, custNum, contactID)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl, _ := template.ParseFiles("web/templates/register.html")
	tmpl.Execute(w, nil)
}

func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		custNum := r.FormValue("customer_number")
		var id int64
		err := database.DB.QueryRow("SELECT id FROM users WHERE customer_number = ?", custNum).Scan(&id)
		if err != nil {
			http.Error(w, "Invalid Customer Number", 401)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "user_id", Value: fmt.Sprintf("%d", id), Path: "/"})
		http.Redirect(w, r, "/", 302)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl, _ := template.ParseFiles("web/templates/login.html")
	tmpl.Execute(w, nil)
}

func Profile(w http.ResponseWriter, r *http.Request) {
	me, err := getUser(r)
	if err != nil {
		http.Redirect(w, r, "/login", 302)
		return
	}

	if r.Method == "POST" {
		r.ParseMultipartForm(10 << 20)
		newTheme := r.FormValue("theme")
		newUsername := r.FormValue("username")
		newDisplayName := r.FormValue("display_name")

		contactID := me.ContactID
		if newUsername != "" && newUsername != me.Username {
			rand.Seed(time.Now().UnixNano())
			contactID = fmt.Sprintf("%s#%d", newUsername, rand.Intn(9000)+1000)
		}

		file, _, err := r.FormFile("profile_picture")
		if err == nil {
			defer file.Close()
			pfp, _ := io.ReadAll(file)
			database.DB.Exec("UPDATE users SET theme=?, username=?, display_name=?, contact_id=?, profile_picture=? WHERE id=?", newTheme, newUsername, newDisplayName, contactID, pfp, me.ID)
		} else {
			database.DB.Exec("UPDATE users SET theme=?, username=?, display_name=?, contact_id=? WHERE id=?", newTheme, newUsername, newDisplayName, contactID, me.ID)
		}

		http.Redirect(w, r, "/profile", 302)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl, _ := template.ParseFiles("web/templates/profile.html")
	tmpl.Execute(w, me)
}

func Index(w http.ResponseWriter, r *http.Request) {
	me, err := getUser(r)
	if err != nil {
		http.Redirect(w, r, "/login", 302)
		return
	}

	if r.Method == "POST" && r.FormValue("action") == "add_friend" {
		targetContact := r.FormValue("contact_id")
		var friendID int64
		if err := database.DB.QueryRow("SELECT id FROM users WHERE contact_id = ?", targetContact).Scan(&friendID); err == nil {
			database.DB.Exec("INSERT IGNORE INTO contacts (user_id, friend_id, status) VALUES (?, ?, 'pending')", me.ID, friendID)
		}
		http.Redirect(w, r, r.URL.String(), http.StatusSeeOther)
		return
	}

	if r.Method == "POST" && r.FormValue("action") == "accept_friend" {
		friendID, _ := strconv.ParseInt(r.FormValue("friend_id"), 10, 64)
		database.DB.Exec("UPDATE contacts SET status='accepted' WHERE user_id = ? AND friend_id = ?", friendID, me.ID)
		database.DB.Exec("INSERT IGNORE INTO contacts (user_id, friend_id, status) VALUES (?, ?, 'accepted')", me.ID, friendID)
		http.Redirect(w, r, r.URL.String(), http.StatusSeeOther)
		return
	}

	if r.Method == "POST" && r.FormValue("action") == "block_user" {
		blockID, _ := strconv.ParseInt(r.FormValue("block_id"), 10, 64)
		database.DB.Exec("INSERT IGNORE INTO blocks (blocker_id, blocked_id) VALUES (?, ?)", me.ID, blockID)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if r.Method == "POST" && r.FormValue("action") == "regenerate_invite" {
		serverID, _ := strconv.ParseInt(r.FormValue("server_id"), 10, 64)
		var ownerID int64
		err := database.DB.QueryRow("SELECT owner_id FROM servers WHERE id = ?", serverID).Scan(&ownerID)
		if err == nil && ownerID == me.ID {
			var newCode string
			for {
				newCode = uuid.New().String()[:8]
				var exists int
				err := database.DB.QueryRow("SELECT 1 FROM servers WHERE invite_code = ?", newCode).Scan(&exists)
				if err == sql.ErrNoRows {
					break
				}
			}
			database.DB.Exec("UPDATE servers SET invite_code = ? WHERE id = ?", newCode, serverID)
		}
		http.Redirect(w, r, r.URL.String(), http.StatusSeeOther)
		return
	}

	if r.Method == "POST" && r.FormValue("action") == "create_server" {
		serverName := r.FormValue("server_name")
		var inviteCode string
		for {
			inviteCode = uuid.New().String()[:8]
			var exists int
			err := database.DB.QueryRow("SELECT 1 FROM servers WHERE invite_code = ?", inviteCode).Scan(&exists)
			if err == sql.ErrNoRows {
				break
			}
		}
		res, err := database.DB.Exec("INSERT INTO servers (name, owner_id, invite_code) VALUES (?, ?, ?)", serverName, me.ID, inviteCode)
		if err == nil {
			serverID, _ := res.LastInsertId()
			resRole, _ := database.DB.Exec("INSERT INTO roles (server_id, name, color) VALUES (?, 'Owner', '#ff0000')", serverID)
			roleID, _ := resRole.LastInsertId()
			database.DB.Exec("INSERT INTO channels (server_id, name) VALUES (?, 'general')", serverID)
			database.DB.Exec("INSERT INTO server_members (server_id, user_id, role_id) VALUES (?, ?, ?)", serverID, me.ID, roleID)
		}
		http.Redirect(w, r, r.URL.String(), http.StatusSeeOther)
		return
	}

	if r.Method == "POST" && r.FormValue("action") == "create_channel" {
		serverID, _ := strconv.ParseInt(r.FormValue("server_id"), 10, 64)
		channelName := r.FormValue("channel_name")
		var ownerID int64
		database.DB.QueryRow("SELECT owner_id FROM servers WHERE id = ?", serverID).Scan(&ownerID)
		if ownerID == me.ID {
			database.DB.Exec("INSERT INTO channels (server_id, name) VALUES (?, ?)", serverID, channelName)
		}
		http.Redirect(w, r, fmt.Sprintf("/?server_id=%d", serverID), http.StatusSeeOther)
		return
	}

	if r.Method == "POST" && r.FormValue("action") == "create_group" {
		groupName := r.FormValue("group_name")
		memberIDs := r.Form["members"]

		res, err := database.DB.Exec("INSERT INTO groups (name) VALUES (?)", groupName)
		if err == nil {
			groupID, _ := res.LastInsertId()
			database.DB.Exec("INSERT INTO group_members (group_id, user_id) VALUES (?, ?)", groupID, me.ID)
			for _, mid := range memberIDs {
				database.DB.Exec("INSERT INTO group_members (group_id, user_id) VALUES (?, ?)", groupID, mid)
			}
		}
		http.Redirect(w, r, r.URL.String(), http.StatusSeeOther)
		return
	}

	if r.Method == "POST" && r.FormValue("action") == "send_msg" {
		r.ParseMultipartForm(10 << 20)
		receiverID, _ := strconv.ParseInt(r.FormValue("receiver_id"), 10, 64)
		groupID, _ := strconv.ParseInt(r.FormValue("group_id"), 10, 64)
		channelID, _ := strconv.ParseInt(r.FormValue("channel_id"), 10, 64)

		var msgContent []byte
		msgType := "text"

		file, _, err := r.FormFile("image")
		if err == nil {
			defer file.Close()
			msgContent, _ = io.ReadAll(file)
			msgType = "image"
		} else {
			msgContent = []byte(r.FormValue("message"))
		}

		var recPubKeyX []byte
		if len(msgContent) > 0 {
			var recipients []int64
			if groupID != 0 {
				rows, _ := database.DB.Query("SELECT user_id FROM group_members WHERE group_id = ?", groupID)
				for rows.Next() {
					var uid int64
					rows.Scan(&uid)
					recipients = append(recipients, uid)
				}
			} else if channelID != 0 {
				var serverID int64
				database.DB.QueryRow("SELECT server_id FROM channels WHERE id = ?", channelID).Scan(&serverID)
				rows, _ := database.DB.Query("SELECT user_id FROM server_members WHERE server_id = ?", serverID)
				for rows.Next() {
					var uid int64
					rows.Scan(&uid)
					recipients = append(recipients, uid)
				}
			} else {
				recipients = append(recipients, receiverID)
			}

			for _, rid := range recipients {
				database.DB.QueryRow("SELECT pub_key_x FROM users WHERE id = ?", rid).Scan(&recPubKeyX)
				sharedKey, _ := crypto.DeriveSharedKey(me.PrivKeyX, recPubKeyX)
				encrypted, nonce, _ := crypto.Encrypt(sharedKey, msgContent)
				signature := crypto.Sign(ed25519.PrivateKey(me.PrivKeyEd), encrypted)

				var gid interface{} = nil
				if groupID != 0 {
					gid = groupID
				}
				var cid interface{} = nil
				if channelID != 0 {
					cid = channelID
				}

				database.DB.Exec("INSERT INTO messages (sender_id, receiver_id, group_id, channel_id, content, nonce, signature, msg_type) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
					me.ID, rid, gid, cid, encrypted, nonce, signature, msgType)

				if rid != me.ID {
					clientsMu.Lock()
					if peerConn, ok := clients[rid]; ok {
						var textToSend string
						if msgType == "image" {
							textToSend = "data:image/png;base64," + base64.StdEncoding.EncodeToString(msgContent)
						} else {
							textToSend = string(msgContent)
						}
						peerConn.WriteJSON(map[string]interface{}{
							"type": "message", "sender": me.Username, "text": textToSend, "msg_type": msgType, "valid": true,
							"sender_pfp": me.PFP(),
						})
					}
					clientsMu.Unlock()
				}
			}

			clientsMu.Lock()
			if myConn, ok := clients[me.ID]; ok {
				var textToSend string
				if msgType == "image" {
					textToSend = "data:image/png;base64," + base64.StdEncoding.EncodeToString(msgContent)
				} else {
					textToSend = string(msgContent)
				}
				myConn.WriteJSON(map[string]interface{}{
					"type": "message", "sender": "Me", "text": textToSend, "msg_type": msgType, "valid": true, "sender_pfp": me.PFP(),
				})
			}
			clientsMu.Unlock()
		}
		http.Redirect(w, r, r.URL.String(), http.StatusSeeOther)
		return
	}

	rows, _ := database.DB.Query("SELECT u.id, u.contact_id, COALESCE(u.display_name, u.username), COALESCE(u.profile_picture, '') FROM users u JOIN contacts c ON u.id = c.friend_id WHERE c.user_id = ?", me.ID)
	var friends []models.User
	for rows.Next() {
		var f models.User
		rows.Scan(&f.ID, &f.ContactID, &f.DisplayName, &f.ProfilePicture)
		friends = append(friends, f)
	}

	reqRows, _ := database.DB.Query("SELECT u.id, u.contact_id, COALESCE(u.display_name, u.username), COALESCE(u.profile_picture, '') FROM users u JOIN contacts c ON u.id = c.user_id WHERE c.friend_id = ? AND c.status = 'pending'", me.ID)
	var requests []models.User
	for reqRows.Next() {
		var u models.User
		reqRows.Scan(&u.ID, &u.ContactID, &u.DisplayName, &u.ProfilePicture)
		requests = append(requests, u)
	}

	groupRows, _ := database.DB.Query("SELECT g.id, g.name FROM groups g JOIN group_members gm ON g.id = gm.group_id WHERE gm.user_id = ?", me.ID)
	var groups []models.Group
	for groupRows.Next() {
		var g models.Group
		groupRows.Scan(&g.ID, &g.Name)
		groups = append(groups, g)
	}

	serverRows, _ := database.DB.Query("SELECT s.id, s.name, s.owner_id, COALESCE(s.invite_code, ''), (SELECT COUNT(*) FROM server_members WHERE server_id = s.id) FROM servers s JOIN server_members sm ON s.id = sm.server_id WHERE sm.user_id = ?", me.ID)
	var servers []models.Server
	for serverRows.Next() {
		var s models.Server
		serverRows.Scan(&s.ID, &s.Name, &s.OwnerID, &s.InviteCode, &s.MemberCount)
		servers = append(servers, s)
	}

	chatWithID, _ := strconv.ParseInt(r.URL.Query().Get("chat_with"), 10, 64)
	groupID, _ := strconv.ParseInt(r.URL.Query().Get("group_id"), 10, 64)
	serverID, _ := strconv.ParseInt(r.URL.Query().Get("server_id"), 10, 64)
	channelID, _ := strconv.ParseInt(r.URL.Query().Get("channel_id"), 10, 64)

	var channels []models.Channel
	if serverID != 0 {
		chanRows, _ := database.DB.Query("SELECT id, server_id, name FROM channels WHERE server_id = ?", serverID)
		for chanRows.Next() {
			var c models.Channel
			chanRows.Scan(&c.ID, &c.ServerID, &c.Name)
			channels = append(channels, c)
		}
	}

	mentionRegex := regexp.MustCompile(`@(\w+)`)

	var messages []struct {
		SenderID   int64
		SenderName string
		SenderPFP  template.URL
		Text       interface{}
		Type       string
		Valid      bool
	}

	if chatWithID != 0 || groupID != 0 || channelID != 0 {
		var peerPubKeyX, peerPubKeyEd []byte
		var sharedKey []byte
		var mRows *sql.Rows

		query := `SELECT m.sender_id, m.content, m.nonce, m.signature, m.msg_type, u.username, u.display_name, u.profile_picture 
				  FROM messages m JOIN users u ON m.sender_id = u.id `

		if groupID != 0 {
			mRows, _ = database.DB.Query(query+"WHERE m.group_id = ? AND m.receiver_id = ? ORDER BY m.created_at ASC", groupID, me.ID)
		} else if channelID != 0 {
			mRows, _ = database.DB.Query(query+"WHERE m.channel_id = ? AND m.receiver_id = ? ORDER BY m.created_at ASC", channelID, me.ID)
		} else {
			database.DB.QueryRow("SELECT pub_key_x, pub_key_ed FROM users WHERE id = ?", chatWithID).Scan(&peerPubKeyX, &peerPubKeyEd)
			sharedKey, _ = crypto.DeriveSharedKey(me.PrivKeyX, peerPubKeyX)
			mRows, _ = database.DB.Query(query+"WHERE m.group_id IS NULL AND m.channel_id IS NULL AND ((m.sender_id = ? AND m.receiver_id = ?) OR (m.sender_id = ? AND m.receiver_id = ?)) ORDER BY m.created_at ASC", me.ID, chatWithID, chatWithID, me.ID)
		}

		for mRows.Next() {
			var senderID int64
			var content, nonce, sig, pfp []byte
			var msgType, username, displayName string
			mRows.Scan(&senderID, &content, &nonce, &sig, &msgType, &username, &displayName, &pfp)

			var signerPub []byte
			if senderID == me.ID {
				signerPub = me.PubKeyEd
			} else if groupID != 0 || channelID != 0 {
				database.DB.QueryRow("SELECT pub_key_ed FROM users WHERE id = ?", senderID).Scan(&signerPub)
			} else {
				signerPub = peerPubKeyEd
			}
			valid := crypto.Verify(ed25519.PublicKey(signerPub), content, sig)

			if groupID != 0 || channelID != 0 {
				var senderKeyX []byte
				database.DB.QueryRow("SELECT pub_key_x FROM users WHERE id = ?", senderID).Scan(&senderKeyX)
				sharedKey, _ = crypto.DeriveSharedKey(me.PrivKeyX, senderKeyX)
			}

			plaintext, err := crypto.Decrypt(sharedKey, content, nonce)
			msgText := string(plaintext)
			var finalContent interface{} = msgText

			if err != nil {
				finalContent = "[Decryption Error]"
			} else if msgType == "image" {
				finalContent = template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(plaintext))
			} else {
				safeText := html.EscapeString(msgText)
				processedText := mentionRegex.ReplaceAllString(safeText, `<span class="mention">@$1</span>`)
				finalContent = template.HTML(processedText)
			}

			var pfpURL template.URL
			if len(pfp) > 0 {
				pfpURL = template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(pfp))
			} else {
				initial := "?"
				if len(displayName) > 0 {
					initial = string(displayName[0])
				} else if len(username) > 0 {
					initial = string(username[0])
				}
				svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><rect width="100" height="100" fill="#555"/><text x="50" y="65" font-family="sans-serif" font-size="50" text-anchor="middle" fill="#fff">%s</text></svg>`, initial)
				pfpURL = template.URL("data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg)))
			}

			senderName := displayName
			if senderName == "" {
				senderName = username
			}

			messages = append(messages, struct {
				SenderID   int64
				SenderName string
				SenderPFP  template.URL
				Text       interface{}
				Type       string
				Valid      bool
			}{senderID, senderName, pfpURL, finalContent, msgType, valid})
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl, err := template.ParseFiles("web/templates/chat.html")
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), 500)
		return
	}
	tmpl.Execute(w, struct {
		Me        *models.User
		Friends   []models.User
		Requests  []models.User
		Groups    []models.Group
		Servers   []models.Server
		Channels  []models.Channel
		ChatWith  int64
		GroupID   int64
		ServerID  int64
		ChannelID int64
		Messages  interface{}
	}{me, friends, requests, groups, servers, channels, chatWithID, groupID, serverID, channelID, messages})
}

var (
	upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
	clients   = make(map[int64]*websocket.Conn)
	clientsMu sync.Mutex
)

func WSHandler(w http.ResponseWriter, r *http.Request) {
	me, err := getUser(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	clientsMu.Lock()
	clients[me.ID] = conn
	clientsMu.Unlock()

	defer func() {
		clientsMu.Lock()
		delete(clients, me.ID)
		clientsMu.Unlock()
		conn.Close()
	}()

	for {
		var msg struct {
			Type       string `json:"type"`
			ReceiverID int64  `json:"receiver_id"`
		}
		if err := conn.ReadJSON(&msg); err != nil {
			break
		}

		if msg.Type == "typing" {
			clientsMu.Lock()
			if peerConn, ok := clients[msg.ReceiverID]; ok {
				peerConn.WriteJSON(map[string]interface{}{
					"type":      "typing",
					"sender_id": me.ID,
				})
			}
			clientsMu.Unlock()
		}
	}
}
