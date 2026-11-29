package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
)

type Chat struct {
	mu      sync.Mutex
	clients map[net.Conn]string
}

func (c *Chat) Add(current_conn net.Conn, name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clients[current_conn] = name
}

func (c *Chat) Remove(current_conn net.Conn) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.clients, current_conn)
}

func (c *Chat) Broadcast(sender_name string, sender_conn net.Conn, sender_text string, inform_flag bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for conn, _ := range c.clients {
		if conn != sender_conn {
			if inform_flag {
				fmt.Fprintln(conn, sender_text)
			} else {
				message := fmt.Sprintf("%s: %s", sender_name, sender_text)
				fmt.Fprintln(conn, message)
			}
		}
	}
}

func main() {
	listener, err := net.Listen("tcp", ":9000")
	chat := Chat{clients: make(map[net.Conn]string)}
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("The server is listening")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Server error: %s", err)
			continue
		}
		go handle(conn, &chat)
	}
}

func handle(conn net.Conn, chat *Chat) {
	defer conn.Close()
	n, err := fmt.Fprintln(conn, "Введите имя: ")
	if n == 0 && err != nil {
		fmt.Printf("It is impossible to send a message to the user. Error: %s", err)
		return
	}

	//
	var start bool = false
	var user_name string
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		user_text := scanner.Text()
		user_text = strings.TrimSpace(user_text)
		if start == false {
			if user_text == "" {
				fmt.Fprintln(conn, "Ошибка при вводе имени, попробуйте еще раз: ")
			} else {
				user_name = user_text
				chat.Add(conn, user_name)
				defer chat.Remove(conn)

				fmt.Printf("%s вступил в чат \n", user_name)
				inform_message := fmt.Sprintf("%s присоединился к чату ", user_name)
				chat.Broadcast(user_name, conn, inform_message, true)

				hello_message := fmt.Sprintf("Привет, %s! Теперь ты можешь начать общение! Введи сообщение: ", user_name)
				fmt.Fprintln(conn, hello_message)
				start = true
			}
			continue
		}
		//основной сценарий
		chat.Broadcast(user_name, conn, user_text, false)
		fmt.Printf("%s: %s\n", user_name, user_text)
	}
	if user_name != "" {
		fmt.Printf("%s вышел из чата \n", user_name)
		//
		inform_message := fmt.Sprintf("%s вышел из чата ", user_name)
		chat.Broadcast(user_name, conn, inform_message, true)
	}
}
