# Project realworld

One Paragraph of project description goes here

## Getting Started

These instructions will get you a copy of the project up and running on your local machine for development and testing purposes. See deployment for notes on how to deploy the project on a live system.

## MakeFile

Build the application
```bash
make build
```

Run the application
```bash
make run
```

## Struct

```
project/
├── api/                        # 接口契约层（DTO / VO）
│   ├── user.go                  # User 模块请求/响应结构
│   ├── order.go                 # Order 模块请求/响应结构
│   └── common.go                # 通用结构（分页、错误响应等）
│
├── cmd/
│   └── server/
│       └── main.go              # 程序入口
│
├── internal/
│   ├── conf/
│   ├── data/                      # 数据访问层
│   │   ├── model/                 # 数据库实体（ORM struct）
│   │   │   └── user.go
│   │   └── user_repo.go           # CRUD / DAO 方法
│   │
│   ├── server/
│   │   ├── http.go
│   │   └── router.go            # 注册路由
│   │
│   └── service/                 # 业务逻辑层
│       ├── user_service.go
│       └── order_service.go
│
├── pkg/                         # 公共工具包
│   ├── logger/
│   ├── config/
│   ├── middleware/
│   └── handler/
│       └── generic_handler.go
│
├── go.mod
└── go.sum
```