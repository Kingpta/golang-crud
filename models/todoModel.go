package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Todo struct {
    ID       primitive.ObjectID `bson:"_id,omitempty" json:"id"`
    TodoId   string             `bson:"todo_id" json:"todo_id"`
    Title    string             `json:"title" validate:"required,min=2,max=100"`
    Details  string             `json:"details" validate:"required,min=2,max=200"`
    Done     bool               `json:"done"`
}
