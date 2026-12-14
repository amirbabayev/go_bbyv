package restapi

import (
	"maps"
	"slices"
	"strings"
)

// Define the Rest API interface. You should not modify the code in this block.

type User struct {
	Name    string
	Owes    map[string]float64
	OwedBy  map[string]float64
	Balance float64
}

type GetUsersRequest struct {
	Users []string
}

type GetUsersResponse struct {
	Users []User
}

type AddUserRequest struct {
	User string
}

type AddUserResponse struct {
	User User
}

type AddIouRequest struct {
	Lender   string
	Borrower string
	Amount   float64
}

type AddIouResponse struct {
	Users []User
}

type RestApi interface {
	GetUsers(GetUsersRequest) GetUsersResponse
	AddUser(AddUserRequest) AddUserResponse
	AddIou(AddIouRequest) AddIouResponse
}

// Your code goes below here. Implement the RestApi interface.

type Api struct {
	users map[string]User
}

func cloneUser(u User) User {
	owes := make(map[string]float64)
	if u.Owes != nil {
		maps.Copy(owes, u.Owes)
	}
	owedBy := make(map[string]float64)
	if u.OwedBy != nil {
		maps.Copy(owedBy, u.OwedBy)
	}
	return User{
		Name:    u.Name,
		Owes:    owes,
		OwedBy:  owedBy,
		Balance: u.Balance,
	}
}

func sortUsers(users []User) {
	slices.SortFunc(users, func(a, b User) int {
		return strings.Compare(a.Name, b.Name)
	})
}

func NewApi(database []User) RestApi {
	db := make(map[string]User, len(database))
	for _, u := range database {
		db[u.Name] = cloneUser(u)
	}
	return &Api{users: db}
}

func (a *Api) GetUsers(req GetUsersRequest) GetUsersResponse {
	res := make([]User, 0)
	if len(req.Users) == 0 {
		for _, u := range a.users {
			res = append(res, cloneUser(u))
		}
	} else {
		for _, name := range req.Users {
			if u, ok := a.users[name]; ok {
				res = append(res, cloneUser(u))
			}
		}
	}
	sortUsers(res)
	return GetUsersResponse{Users: res}
}

func (a *Api) AddUser(req AddUserRequest) AddUserResponse {
	u := User{
		Name:    req.User,
		Owes:    make(map[string]float64),
		OwedBy:  make(map[string]float64),
		Balance: 0,
	}
	a.users[req.User] = u
	return AddUserResponse{User: cloneUser(u)}
}

func (a *Api) AddIou(req AddIouRequest) AddIouResponse {
	lender := a.users[req.Lender]
	borrower := a.users[req.Borrower]

	// Net out existing opposite debts between lender and borrower
	if existingDebt, ok := lender.Owes[req.Borrower]; ok {
		if existingDebt > req.Amount {
			lender.Owes[req.Borrower] = existingDebt - req.Amount
			borrower.OwedBy[req.Lender] = existingDebt - req.Amount
		} else if existingDebt < req.Amount {
			delete(lender.Owes, req.Borrower)
			delete(borrower.OwedBy, req.Lender)
			diff := req.Amount - existingDebt
			lender.OwedBy[req.Borrower] += diff
			borrower.Owes[req.Lender] += diff
		} else {
			delete(lender.Owes, req.Borrower)
			delete(borrower.OwedBy, req.Lender)
		}
	} else {
		lender.OwedBy[req.Borrower] += req.Amount
		borrower.Owes[req.Lender] += req.Amount
	}

	lender.Balance += req.Amount
	borrower.Balance -= req.Amount

	a.users[req.Lender] = lender
	a.users[req.Borrower] = borrower

	res := []User{cloneUser(lender), cloneUser(borrower)}
	sortUsers(res)
	return AddIouResponse{Users: res}
}