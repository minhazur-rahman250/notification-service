# Notification service

A Go service that handles notifications, certificates, course search and statistics for a [learning platform built on NestJS](https://github.com/minhazur-rahman250/nextjs_-_golang-merge).

Built with Go, [Gin](https://github.com/gin-gonic/gin) and PostgreSQL. The platform statistics run their three counts at the same time with goroutines.

## Endpoints

| Method and path | What it does |
|---|---|
| `POST /notifications` | Create a notification |
| `GET /notifications/:email` | List a person's notifications |
| `PATCH /notifications/:id/read` | Mark one as read |
| `GET /notifications/unread-count/:email` | Count unread notifications |
| `POST /certificates` | Generate a certificate |
| `GET /certificates/:id/download` | Download it |
| `GET /certificates/student/:email` | List a student's certificates |
| `GET /analytics/platform` | Totals for the platform |
| `GET /analytics/certificates-by-course` | Certificates for each course |
| `POST /search/index` | Add a course to the search index |
| `GET /search/courses` | Search courses |
| `DELETE /search/index/:courseId` | Remove a course from the index |

## Run it

You need Go and PostgreSQL. Set `PORT`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD` and `DB_NAME` in the environment or in a `.env` file, then:

```bash
go run .
```
