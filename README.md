# Order Processing Platform

A production-inspired microservices project built with Go to learn and implement:

- Go Backend Development
- REST APIs
- JWT Authentication
- PostgreSQL
- Kafka
- Docker
- Event-Driven Architecture
- Microservices Communication

---

## Project Goal

The goal of this project is to simulate a real-world order processing system similar to Amazon, Flipkart, or Zomato and progressively evolve it from a simple service into a complete microservices architecture.

This project is being built in phases to understand how modern backend systems are designed and scaled.



## Architecture

        text
        Frontend
            |
            v
        Auth Service
            |
        JWT
            |
            v
        Order Service
            |
        Kafka
            |
        +-----------+------------+
        |            |           |
        v            v           v

        Inventory  Notification  Analytics
        Service     Service      Service



## Services

### Auth Service

Responsibilities:

* User Registration
* User Login
* JWT Token Generation
* Password Hashing (bcrypt)
* OTP Verification (Future)


### Order Service

Responsibilities:

* Create Orders
* View Orders
* Update Order Status
* Publish Events to Kafka


### Inventory Service

Responsibilities:

* Consume Order Events
* Manage Product Inventory
* Reserve Stock
* Publish Inventory Events


### Notification Service

Responsibilities:

* Consume Kafka Events
* Send Email Notifications
* Order Confirmation
* OTP Emails


### Analytics Service

Responsibilities:

* Consume System Events
* Generate Order Statistics
* Generate Business Metrics


## Tech Stack

### Backend

* Go
* Gin
* GORM

### Database

* PostgreSQL

### Authentication

* JWT
* bcrypt

### Messaging

* Apache Kafka

### Containerization

* Docker
* Docker Compose

### Email

* Gmail SMTP


## Repository Structure

order-processing-platform/

├── deployments/
│   ├── docker-compose.yml
│
├── docs/
│
├── services/
│   ├── auth-service/
│   ├── inventory-service/
│   ├── notification-service/
│   └── order-service/
│
├── .gitignore
└── README.md

## Development Phases

### Phase 1

Order Service

Features:

* Create Order API
* Get Orders API
* Update Order Status API
* PostgreSQL Integration

Status:

IN PROGRESS

### Phase 2

Authentication Service

Features:

* Register User
* Login User
* JWT Authentication
* Password Hashing

Status: 

PLANNED

---

### Phase 3

Dockerization

Features:

* Dockerfile
* Docker Compose
* PostgreSQL Container

Status:

PLANNED

---

### Phase 4

Kafka Integration

Features:

* Kafka Producer
* Kafka Consumer
* Order Events

Status:

PLANNED

---

### Phase 5

Inventory Service

Features:

* Inventory Management
* Stock Reservation
* Inventory Events

Status:

PLANNED

---

### Phase 6

Notification Service

Features:

* Gmail SMTP Integration
* Order Confirmation Emails
* Event-Based Notifications

Status:

PLANNED

---

### Phase 7

Analytics Service

Features:

* Event Consumption
* Metrics Dashboard
* Order Analytics

Status:

PLANNED

---

### Phase 8

OTP & Password Reset

Features:

* Forgot Password
* OTP Verification
* Password Reset

Status:

PLANNED

---

### Phase 9

Redis Integration

Features:

* OTP Storage
* Caching

Status:

PLANNED

---

### Phase 10

Observability

Features:

* Prometheus
* Grafana
* Metrics Monitoring

Status:

PLANNED

---

## Future Enhancements

* API Gateway
* Kubernetes Deployment
* CI/CD Pipeline
* Distributed Tracing
* Rate Limiting
* Role-Based Access Control (RBAC)

---

## Learning Objectives

This project is focused on understanding:

* Clean Architecture
* Microservices Design
* Event-Driven Systems
* Authentication & Authorization
* Containerization
* Backend Scalability
* Production-Grade Go Development

---

## Author

Aman Arora

Software Engineer | Go Backend | Spring Boot | Microservices


