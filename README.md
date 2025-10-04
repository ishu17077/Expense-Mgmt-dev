# Expense Management System (Odoo-Inspired)

A comprehensive expense management system built with Next.js (frontend) and Go (backend), featuring OCR receipt scanning, multi-level approval workflows, and role-based access control.

## 🌟 Features

### Core Functionality
- **OCR Receipt Scanning**: Upload receipt images for automatic data extraction using Google Gemini AI
- **Multi-Currency Support**: Handle expenses in different currencies (INR, USD, EUR, etc.)
- **Approval Workflows**: Configurable multi-level approval chains (Manager → Finance → Director)
- **Role-Based Access Control**: Different views and permissions for Admin, Manager, Finance, and Directors
- **Real-time Status Tracking**: Track expense status (Draft, Submitted, Waiting Approval, Approved, Rejected)

### User Roles
- **Employee**: Submit expenses, upload receipts, track approval status
- **Manager**: Review and approve team expenses
- **Finance**: Oversee financial approvals and compliance
- **Director**: Final approval authority
- **Admin**: Configure approval rules and manage system settings

### Technical Features
- **Next.js 15** with React 19 and Turbopack for fast development
- **Go Backend** with Gin framework for high-performance API
- **PostgreSQL** database with Drizzle ORM
- **Better Auth** for authentication and authorization
- **Google Gemini AI** for OCR and receipt parsing
- **Tailwind CSS** with shadcn/ui components for modern UI

## 📁 Project Structure

```
Expense-Mgmt-Odoo/
├── frontend/                 # Next.js frontend application
│   ├── app/                  # Next.js app router pages
│   │   ├── dashboard/        # Dashboard pages for different roles
│   │   │   ├── admin/        # Admin approval rules configuration
│   │   │   ├── manager/      # Manager view for approvals
│   │   │   └── employee/     # Employee expense submission
│   │   ├── login/            # Authentication pages
│   │   └── signup/
│   ├── apis/                 # API client functions
│   │   └── ocr_functions.ts  # OCR integration with Gemini AI
│   ├── components/           # Reusable UI components
│   ├── db/                   # Database schema and connection
│   │   ├── schema.ts         # Drizzle ORM schema
│   │   └── index.ts          # Database connection
│   ├── lib/                  # Utility functions and auth
│   │   ├── auth.ts           # Better Auth configuration
│   │   └── auth-client.ts    # Client-side auth utilities
│   └── public/               # Static assets
│
└── backend/                  # Go backend API
    ├── models/               # Data models
    │   ├── employee.go       # Employee model
    │   ├── receipt.go        # Receipt/expense model
    │   ├── admin.go          # Admin model
    │   ├── company.go        # Company model
    │   └── approval_chain.go # Approval chain model
    ├── routes/               # API route handlers
    │   ├── employee_router.go
    │   ├── receipt_router.go
    │   └── approval_chain_router.go
    ├── helpers/              # Helper functions
    │   ├── access_level.go   # Role/access level management
    │   ├── status_helper.go  # Status management
    │   ├── currency.go       # Currency handling
    │   └── approval_process.go # Approval workflow logic
    ├── database/             # Database utilities
    ├── constants/            # Application constants
    └── main.go               # Application entry point
```

## 🚀 Getting Started

### Prerequisites

- **Node.js** 18+ and npm/yarn/pnpm
- **Go** 1.24+
- **PostgreSQL** database
- **Google Gemini API Key** (for OCR functionality)

### Frontend Setup

1. Navigate to the frontend directory:
   ```bash
   cd frontend
   ```

2. Install dependencies:
   ```bash
   npm install
   # or
   yarn install
   # or
   pnpm install
   ```

3. Create a `.env` file with the following variables:
   ```env
   DATABASE_URL=postgresql://user:password@localhost:5432/expense_mgmt
   BETTER_AUTH_SECRET=your-auth-secret-key
   BETTER_AUTH_URL=http://localhost:3000
   ```

4. Run database migrations:
   ```bash
   npm run db:push
   # or
   npx drizzle-kit push
   ```

5. Start the development server:
   ```bash
   npm run dev
   ```

6. Open [http://localhost:3000](http://localhost:3000) in your browser

### Backend Setup

1. Navigate to the backend directory:
   ```bash
   cd backend
   ```

2. Install Go dependencies:
   ```bash
   go mod download
   ```

3. Create a configuration file or set environment variables for:
   - Database connection string
   - Server port
   - API keys (if needed)

4. Run the backend server:
   ```bash
   go run main.go
   ```

## 🔑 API Key Configuration

### Google Gemini API (OCR)

⚠️ **Security Note**: The current implementation includes a hardcoded API key in `frontend/apis/ocr_functions.ts`. For production, you should:

1. Move the API key to environment variables:
   ```env
   GEMINI_API_KEY=your-api-key-here
   ```

2. Update the code to read from environment variables:
   ```typescript
   const GEMINI_API_KEY = process.env.GEMINI_API_KEY
   ```

3. Never commit API keys to version control

## 💡 Usage

### For Employees

1. **Login** to your account
2. Navigate to **Dashboard → Employee**
3. **Upload Receipt**: Click upload button and select receipt image
4. **OCR Processing**: System automatically extracts:
   - Store name/category
   - Total amount
   - Currency
   - Line items
5. **Review & Submit**: Verify extracted data and submit for approval
6. **Track Status**: Monitor approval progress

### For Managers/Approvers

1. Navigate to **Dashboard → Manager**
2. Review pending expense requests
3. Approve or reject with remarks
4. View approval history

### For Admins

1. Navigate to **Dashboard → Admin**
2. Configure approval rules:
   - Set approval chain (Manager → Finance → Director)
   - Define approval thresholds
   - Manage user roles and permissions
3. View system-wide expense reports

## 🗄️ Database Schema

### Frontend (Drizzle ORM)
- **user**: User authentication and profile
- **session**: User sessions
- **account**: OAuth accounts
- **organization**: Company/organization data
- **member**: Organization membership
- **invitation**: Organization invitations
- **verification**: Email verification

### Backend (Go Models)
- **Employee**: User profiles with roles
- **Receipt**: Expense records
- **Company**: Organization data
- **Admin**: Administrative users
- **ApprovalChain**: Approval workflow configuration
- **Request**: Approval requests

## 🛠️ Technology Stack

### Frontend
- **Framework**: Next.js 15 with App Router
- **UI Library**: React 19
- **Styling**: Tailwind CSS 4
- **Component Library**: Radix UI / shadcn/ui
- **Form Handling**: React Hook Form + Zod validation
- **Database ORM**: Drizzle ORM
- **Authentication**: Better Auth
- **AI/OCR**: Google Generative AI (Gemini)
- **Icons**: Lucide React

### Backend
- **Language**: Go 1.24
- **Framework**: Gin (HTTP web framework)
- **Database Driver**: lib/pq (PostgreSQL)
- **Validation**: go-playground/validator
- **Serialization**: sonic (JSON)

### Database
- **PostgreSQL**: Primary database
- **Neon**: Serverless PostgreSQL (frontend connection)

## 📝 Available Scripts

### Frontend
```bash
npm run dev      # Start development server with Turbopack
npm run build    # Build for production
npm run start    # Start production server
npx drizzle-kit push  # Push database schema changes
```

### Backend
```bash
go run main.go   # Run development server
go build         # Build production binary
go test ./...    # Run tests
```

## 🔐 Security Considerations

1. **Environment Variables**: Store sensitive data in `.env` files (excluded from git)
2. **API Keys**: Never commit API keys to version control
3. **Authentication**: Uses Better Auth for secure session management
4. **Database**: Use prepared statements to prevent SQL injection
5. **CORS**: Configure appropriate CORS policies for production

## 🚧 Development Status

This is an active development project. Current implementation includes:
- ✅ Basic authentication and authorization
- ✅ OCR receipt scanning with Gemini AI
- ✅ Multi-role dashboard views
- ✅ Approval workflow structure
- 🚧 Backend API endpoints (in progress)
- 🚧 Complete approval chain logic
- 🚧 Reporting and analytics

## 📄 License

This project is intended for educational and development purposes.

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📞 Support

For issues, questions, or contributions, please open an issue in the repository.

---

Built with ❤️ using Next.js and Go
