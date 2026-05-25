package main

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"  // go get -u github.com/go-sql-driver/mysql
)

func main() {
	var db *sql.DB
	var id, title string
	dsn := "root:000000@tcp(127.0.0.1:3306)/iqiyimovie?charset=utf8mb4&parseTime=True"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println("连接错误：", err)
		return
	}
	sqlStr := "select movie_id, title from movie_data limit 0, 10;"
	rows, err := db.Query(sqlStr)
	if err == nil {
		for rows.Next() {
			err = rows.Scan(&id, &title)
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Println(id, title)
		}
	} else {
		fmt.Println(err)
	}
	defer db.Close()
}
