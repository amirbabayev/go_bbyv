# Step 1: Use the official Golang image based on Alpine Linux for a small footprint
FROM golang:1.24-alpine

# Step 2: Set the working directory inside the container
WORKDIR /app

# Step 3: Copy go.mod and go.sum files to install dependencies
# This is done before copying the whole code to utilize Docker's layer caching
COPY go.mod go.sum ./

# Step 4: Download all necessary Go modules
RUN go mod download

# Step 5: Copy the rest of the source code into the container
COPY . .

# Step 6: Build the Go application into a binary named 'main'
RUN go build -o main .

# Step 7: Define the command to run the executable when the container starts
CMD ["go", "run", "main.go"]