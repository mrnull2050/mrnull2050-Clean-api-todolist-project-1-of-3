package models

import "database/sql"

type Models struct {
	User UserModel
	Task TaskModel
}

func NewModels(db *sql.DB) Models {
	return Models{
		User: UserModel{DB: db},
		Task: TaskModel{DB: db},
	}
}
