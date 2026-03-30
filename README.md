# gRPC Student Service (Golang) - 6609650699

สร้าง gRPC Service ด้วยภาษา Go โดยมีฟังก์ชัน (RPC methods) `GetStudent` และ `ListStudents`

## Assignments
* **Task 1: ฟังก์ชัน `ListStudents`:** เพิ่มเมธอดสำหรับดึงข้อมูลรายชื่อนักศึกษาออกมาเป็นรูปแบบ List
* **Task 2: เพิ่มฟิลด์ `phone`:** เพิ่มฟิลด์เก็บข้อมูลเบอร์โทรศัพท์ (phone) ใน `StudentResponse` และอัปเดตให้ทั้งฝั่ง Server และ Client รองรับการแสดงผลข้อมูลนี้

## โครงสร้างโปรเจกต์
```text
grpc-student-6609650699/
│
├── client/
│   └── client.go              # โค้ดการทำงานของฝั่ง gRPC Client
├── proto/
│   └── student.proto          # ไฟล์กำหนดโครงสร้าง Protocol Buffers
├── server/
│   └── server.go              # โค้ดการทำงานของฝั่ง gRPC Server
├── studentpb/
│   ├── student_grpc.pb.go     # ไฟล์โค้ดอินเทอร์เฟซของ Client/Server
│   └── student.pb.go          # ไฟล์โค้ดโครงสร้างข้อมูล (Message)
├── go.mod
└── go.sum
```

## สิ่งที่ต้องติดตั้ง
- Go
- Protocol Buffers compiler (protoc)
- ปลั๊กอิน Go สำหรับ protoc
```text
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

## How to Run
1. จัดการ Dependencies
```text
go mod tidy
```
2. สร้างโค้ด gRPC ใหม่ (เมื่อมีการแก้ไขไฟล์ .proto)
```text
protoc --go_out=. --go-grpc_out=. proto/student.proto
```
3. รัน Server
```text
go run server/server.go
```
4. รัน Client
```text
go run client/client.go
```

## การทดสอบด้วย Postman
* เลือกประเภท Request เป็น gRPC
* ระบุ URL เป็น `localhost:50051` และ Import ไฟล์ `proto/student.proto` เพื่อทดสอบฟังก์ชันต่าง ๆ
