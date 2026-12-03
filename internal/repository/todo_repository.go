package repository

import(
	"github.com/jackc/pgx/v5/pgxpool"
	"todo_api/internal/models"
	"context"
	"time"
)

func CreateTodo(pool *pgxpool.Pool, userID string, title string, completed bool)(*models.Todo,error){
	var ctx context.Context
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string=`
	INSERT INTO todos(user_id, title, completed)
	VALUES($1,$2,$3)
	RETURNING id,user_id,title,completed,created_at,updated_at`

	var todo models.Todo

	var err error =  pool.QueryRow(ctx, query, userID, title, completed).Scan(
		&todo.ID,
		&todo.UserID,
		&todo.Title,
		&todo.Completed,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)

	if err != nil{
		return nil,err
	}

	return &todo,nil
}

func GetAllTodos(pool *pgxpool.Pool, userID string)([]models.Todo,error){
	var ctx context.Context
	var cancel context.CancelFunc
	ctx,cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string = `
	SELECT id,title,completed, created_at,updated_at
	FROM todos
	WHERE user_id=$1
	ORDER BY created_at desc`

	var rows, err = pool.Query(ctx,query,userID)

	if err!=nil{
	return nil,err
	}
	defer rows.Close()

	var todos []models.Todo = []models.Todo{}

	for rows.Next(){
	var todo models.Todo

	err = rows.Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)

	if err!= nil{
		return nil,err
	}

	todos = append(todos,todo)
	}

	if err = rows.Err(); err!=nil{
		return nil, err
	}

	return todos,nil
}

func GetTodoByID(pool *pgxpool.Pool, userID string, id int)(*models.Todo, error){
	var ctx context.Context
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	var query string=`
	SELECT id, title, completed, created_at,updated_at
	FROM todos
	WHERE id=$1 AND user_id=$2`

	var todo models.Todo

	var err error = pool.QueryRow(ctx, query, id, userID).Scan(
	&todo.ID,
	&todo.Title,
	&todo.Completed,
	&todo.CreatedAt,
	&todo.UpdatedAt,
	)

	if err!= nil{
		return nil,err
	}

	return &todo,nil
} 

func UpdateTodo(pool *pgxpool.Pool, userID string, id int, title *string, completed *bool)(*models.Todo, error){
	var ctx context.Context
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string=`
	UPDATE todos
	SET title=COALESCE($1, title), completed=COALESCE($2, completed), updated_at=CURRENT_TIMESTAMP
	WHERE id=$3 AND user_id=$4
	RETURNING id,title,completed,created_at,updated_at`

	var todo models.Todo

	var err error= pool.QueryRow(ctx,query,title,completed,id,userID).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)

	if err != nil{
		return nil,err
	}
	return &todo,nil
}