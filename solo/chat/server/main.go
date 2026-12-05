package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
	"errors"
)

type Client struct {
	client_conn net.Conn
	name        string
	out         chan string
}

type Chat struct {
	mu      sync.Mutex
	clients map[*Client]struct{}
}

func (c *Chat) Add(current_client *Client) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clients[current_client] = struct{}{}
}

func (c *Chat) Remove(current_client *Client) {
	c.mu.Lock()
	defer c.mu.Unlock()
	close(current_client.out)
	delete(c.clients, current_client)
}

func (c *Chat) Broadcast(sender_name string, sender_conn net.Conn, sender_text string, inform_flag bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for client := range c.clients {
		if client.client_conn != sender_conn {
			if inform_flag {
				select {
					case client.out <- sender_text:
					default:
						client.client_conn.Close()
				}
				
			} else {
				message := fmt.Sprintf("%s: %s", sender_name, sender_text)
				select {
					case client.out <- message:
					default:
						client.client_conn.Close()
				}
			}
		}
	}
}

func (c *Chat) Users() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	answer := []string{}
	for client := range c.clients {
		answer = append(answer, client.name)
	}
	return answer
}

func main() {
	listener, err := net.Listen("tcp", ":9000")
	chat := Chat{clients: make(map[*Client]struct{})}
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
	var wg sync.WaitGroup
	defer conn.Close()
	defer wg.Wait()
	n, err := fmt.Fprintln(conn, "Введите имя: ")
	if n == 0 && err != nil {
		fmt.Printf("It is impossible to send a message to the user. Error: %s", err)
		return
	}

	//
	var start bool = false
	var user_name string
	var current_client Client
	scanner := bufio.NewScanner(conn)
	idleTime := 10 * time.Second
	OuterLoop:
	for {
		conn.SetReadDeadline(time.Now().Add(idleTime))
		if !scanner.Scan() {
			break
		}
		user_text := scanner.Text()
		user_text = strings.TrimSpace(user_text)
		if start == false {
			if user_text == "" {
				fmt.Fprintln(conn, "Ошибка при вводе имени, попробуйте еще раз: ")
			} else {
				user_name = user_text
				current_client = Client{client_conn: conn, name: user_name, out: make(chan string, 16)}
				chat.Add(&current_client)
				defer chat.Remove(&current_client)

				wg.Add(1)
				go Writer(&current_client, &wg)
				

				fmt.Printf("%s вступил в чат \n", user_name)
				inform_message := fmt.Sprintf("%s присоединился к чату ", user_name)
				chat.Broadcast(user_name, conn, inform_message, true)

				hello_message := fmt.Sprintf("Привет, %s! Теперь ты можешь начать общение! Введи сообщение: ", user_name)
				current_client.out <- hello_message
				start = true
			}
			continue
		}
		//работа с командами
		if strings.HasPrefix(user_text, "/") {
			switch(user_text){
				case "/users":
					online_users := chat.Users()
					for _, user := range online_users {
						current_client.out <- user
					}
					continue

				case "/quit":
					current_client.out <- "Пока!"
					break OuterLoop
					
				default:
					current_client.out <- "Неизвестная команда"
					continue
			}
		}
		//основной сценарий
		chat.Broadcast(user_name, conn, user_text, false)
		fmt.Printf("%s: %s\n", user_name, user_text)
	}
	//Выход из-за неактивности
	var netErr net.Error
	timeError := errors.As(scanner.Err(), &netErr) && netErr.Timeout() 
	if timeError && user_name != "" {
		current_client.out <- "Отключён за бездействие"
		//
		fmt.Printf("%s вышел из чата \n", user_name)
		inform_message := fmt.Sprintf("%s вышел из чата ", user_name)
		chat.Broadcast(user_name, conn, inform_message, true)
	} else if timeError && user_name == "" {
		fmt.Fprintln(conn, "Отключён за бездействие")
	}
	//Стандартный выход
	if user_name != "" && timeError == false{
		fmt.Printf("%s вышел из чата \n", user_name)
		//
		inform_message := fmt.Sprintf("%s вышел из чата ", user_name)
		chat.Broadcast(user_name, conn, inform_message, true)
	}
}

func Writer(c *Client, wg *sync.WaitGroup) {
	defer wg.Done()
	for data := range c.out {
		c.client_conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		_, err := fmt.Fprintln(c.client_conn, data)
		if err != nil {
			c.client_conn.Close()
		}
	}
}
