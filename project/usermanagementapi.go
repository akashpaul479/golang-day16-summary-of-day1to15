package project

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

type Appconfig struct {
	DBUser     string
	DBPassword string
	DBName     string
	DBHost     string
	Serverport string
}

func Loadconfig() Appconfig {
	return Appconfig{
		DBUser:     getEnv("DB_User", "root"),
		DBPassword: getEnv("DB_Password", ""),
		DBName:     getEnv("DB_Name", "userdb"),
		DBHost:     getEnv("DB_Host", "localhost"),
		Serverport: getEnv("port", "8080"),
	}
}
func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

// --- connect to database ---
func Connect(cfg Appconfig) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:3306)/%s?parseTime=true",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBName)
	fmt.Printf("Connecting as user=%q host=%q db=%q\n", cfg.DBUser, cfg.DBHost, cfg.DBName)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	return db, db.Ping()
}

type User struct {
	ID    int
	Name  string
	Email string
}

// -- user_repository CRUD operation ---
type UserRepository struct {
	DB *sql.DB
}

func (r *UserRepository) Create(name, email string) (int, error) {
	res, err := r.DB.Exec("INSERT INTO	users (name , email) VALUES(? , ?)", name, email)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return int(id), nil
}
func (r *UserRepository) Getall() ([]User, error) {
	rows, err := r.DB.Query("SELECT id , name, email FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []User
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name, &u.Email)
		list = append(list, u)
	}
	return list, nil
}
func (r *UserRepository) Update(id int, name, email string) (bool, error) {
	res, err := r.DB.Exec("UPDATE users SET name=?,email=? WHERE id=?", name, email, id)
	if err != nil {
		return false, err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}
func (r *UserRepository) Delete(id int) (bool, error) {
	res, err := r.DB.Exec("DELETE FROM users WHERE id =?", id)
	if err != nil {
		return false, err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

// ---services ---

type Userservices struct {
	Repo *UserRepository
}

func NewUserService(repo *UserRepository) *Userservices {
	return &Userservices{Repo: repo}
}
func (s *Userservices) Createuser(user *User) (int, error) {
	return s.Repo.Create(user.Name, user.Email)
}
func (s *Userservices) Getuser() ([]User, error) {
	return s.Repo.Getall()
}
func (s *Userservices) UpdateUser(user *User) (bool, error) {
	return s.Repo.Update(user.ID, user.Name, user.Email)
}
func (s *Userservices) DeleteUser(user *User) (bool, error) {
	return s.Repo.Delete(user.ID)
}

// --- HTTP Handler---

type Userhandler struct {
	Service *Userservices
}

func Newuserhandler(service *Userservices) *Userhandler {
	return &Userhandler{Service: service}
}
func (h *Userhandler) CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid json body:"+err.Error(), http.StatusBadRequest)
		return
	}
	if req.Name == "" || req.Email == "" {
		http.Error(w, "name and email required", http.StatusBadRequest)
		return
	}
	u := &User{Name: req.Name, Email: req.Email}
	id, err := h.Service.Createuser(u)
	if err != nil {
		http.Error(w, "Failed to create user:"+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]int{"id": id})
}
func (h *Userhandler) GetUserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	users, err := h.Service.Getuser()
	if err != nil {
		http.Error(w, "Failed to fetch users:"+err.Error(), http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(users)
}
func (h *Userhandler) UpdatdeUserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-Type", "application/json")
	vars := mux.Vars(r)
	idstr, ok := vars["id"]
	if !ok || idstr == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(idstr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var req struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json:"+err.Error(), http.StatusInternalServerError)
		return
	}
	if req.Name == "" || req.Email == "" {
		http.Error(w, "name and email required", http.StatusBadRequest)
		return
	}
	u := &User{
		ID:    id,
		Name:  req.Name,
		Email: req.Email,
	}
	updated, err := h.Service.UpdateUser(u)
	if err != nil {
		http.Error(w, "failed to update user"+err.Error(), http.StatusInternalServerError)
		return
	}
	if !updated {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(u)
}
func (h *Userhandler) DeleteuserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-Type", "application/json")
	vars := mux.Vars(r)
	idstr, ok := vars["id"]
	if !ok || idstr == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(idstr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	u := &User{ID: id}
	deleted, err := h.Service.DeleteUser(u)
	if err != nil {
		http.Error(w, "failed to delete user"+err.Error(), http.StatusInternalServerError)
		return
	}
	if !deleted {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusFound)
}

//  --- gorilla mux ---

func New(handler *Userhandler) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/users", handler.CreateUserHandler).Methods("POST")
	r.HandleFunc("/users", handler.GetUserHandler).Methods("GET")
	r.HandleFunc("/users/{id}", handler.UpdatdeUserHandler).Methods("PUT")
	r.HandleFunc("/users/{id}", handler.DeleteuserHandler).Methods("DELETE")
	return r
}
func Usermanagementapi() {
	cfg := Loadconfig()

	database, err := Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	repo := &UserRepository{DB: database}
	service := &Userservices{Repo: repo}
	handler := &Userhandler{Service: service}

	r := New(handler)
	log.Println("server running on port:", cfg.Serverport)
	http.ListenAndServe(":"+cfg.Serverport, r)

}
