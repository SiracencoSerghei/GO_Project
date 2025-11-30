package repository

type UserRepo struct {}

func (r *UserRepo) FindUser(id int) string {
    return "SergheiFromDB"
}

