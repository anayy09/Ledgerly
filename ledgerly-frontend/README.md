# Ledgerly Frontend

A production-ready Splitwise-style expense tracker built with Next.js, Chakra UI v3, TanStack Query, and TypeScript.

## Features

- User authentication (signup, login, magic-link verification)
- Group management (create, invite members)
- Expense tracking (equal, percentage, shares, itemized splits)
- Multi-currency support
- Debt simplification and settlements
- Analytics and reporting
- PWA support
- i18n and accessibility

## Tech Stack

- **Framework**: Next.js 14 (App Router)
- **UI**: Chakra UI v3
- **State Management**: TanStack Query
- **Forms**: React Hook Form + Zod
- **API**: Fetch with typed client
- **Testing**: Vitest + RTL, Playwright
- **PWA**: next-pwa

## Getting Started

1. Install dependencies:
   ```bash
   npm install
   ```

2. Set up environment variables:
   Copy `.env.example` to `.env.local` and fill in:
   ```
   API_BASE_URL=http://localhost:8000/api
   NEXT_PUBLIC_APP_NAME=Ledgerly
   ```

3. Run the development server:
   ```bash
   npm run dev
   ```

4. Open [http://localhost:3000](http://localhost:3000) in your browser.

## Scripts

- `npm run dev` - Start development server
- `npm run build` - Build for production
- `npm run start` - Start production server
- `npm run lint` - Run ESLint
- `npm run test` - Run unit tests
- `npm run test:e2e` - Run e2e tests

## Project Structure

```
app/                 # Next.js app directory
components/          # Reusable UI components
hooks/               # Custom React hooks
lib/                 # Utilities and API client
styles/              # Theme and global styles
types/               # TypeScript type definitions
tests/               # Unit tests
e2e/                 # End-to-end tests
public/              # Static assets
```

## Backend Integration

Point to your backend API by setting `API_BASE_URL` in `.env.local`. The API client expects the following endpoints:

- `POST /auth/login`
- `POST /auth/signup`
- `GET /auth/me`
- `GET /groups`
- `POST /groups`
- `GET /groups/:id`
- `GET /groups/:id/expenses`
- etc.

## Deployment

Build the app for production:

```bash
npm run build
npm run start
```

For PWA, ensure the manifest.json and icons are in `public/`.

## Contributing

1. Run tests: `npm run test`
2. Run e2e tests: `npm run test:e2e`
3. Lint: `npm run lint`

## License

MIT