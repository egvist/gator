package main

import (
    "context"
    "fmt"
    "time"

    "github.com/egvist/gator/internal/database"
    "github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
    if len(cmd.args) != 1 {
        return fmt.Errorf("login requires a username")
    }

    username := cmd.args[0]

    user, err := s.db.GetUser(
        context.Background(),
        username,
    )
    if err != nil {
        return err
    }

    err = s.cfg.SetUser(user.Name)
    if err != nil {
        return err
    }

    fmt.Printf("User has been set to %s\n", user.Name)

    return nil
}

func handlerRegister(s *state, cmd command) error {
    if len(cmd.args) != 1 {
        return fmt.Errorf("register requires a username")
    }

    username := cmd.args[0]
    now := time.Now()

    params := database.CreateUserParams{
        ID:        uuid.New(),
        CreatedAt: now,
        UpdatedAt: now,
        Name:      username,
    }

    user, err := s.db.CreateUser(
        context.Background(),
        params,
    )
    if err != nil {
        return err
    }

    err = s.cfg.SetUser(user.Name)
    if err != nil {
        return err
    }

    fmt.Printf("User %s was created successfully\n", user.Name)
    fmt.Printf("User details: %+v\n", user)

    return nil
}


func handlerReset(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("reset does not take any arguments")
	}

	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return err
	}

	fmt.Println("All users have been deleted successfully")

	return nil
}


func handlerUsers(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("list does not take any arguments")
	}

	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}

	for _, user := range users {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}