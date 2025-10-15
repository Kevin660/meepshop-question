# Banking System Frontend

A simple banking system frontend built with Vue.js 3 and Bootstrap 5, integrated with Go backend API.

## Features

### 🏦 Account Management
- **Create Account**: Set account name and initial balance
- **View Accounts**: Display all account details
- **Delete Account**: Remove unnecessary accounts

### 💰 Banking Operations
- **Deposit**: Add funds to specified account
- **Withdraw**: Extract funds from specified account
- **Transfer**: Move funds between accounts
- **Transaction History**: View complete transaction history

### 🎨 User Interface
- **Responsive Design**: Support desktop and mobile devices
- **Modern UI**: Using Bootstrap 5 and Bootstrap Icons
- **Real-time Notifications**: Instant feedback for operations
- **Intuitive Interface**: Easy-to-use modal dialogs

## Technology Stack

- **Vue.js 3**: Frontend framework
- **Bootstrap 5**: CSS framework
- **Bootstrap Icons**: Icon library
- **Fetch API**: HTTP requests

## Quick Start

### 1. Start Backend Service

First ensure the Go backend service is running:

```bash
cd q2_backend
go run cmd/server/main.go
```

Backend service will run at `http://localhost:8080`.

### 2. Start Frontend Service

Several ways to run the frontend:

#### Method 1: Using Python Simple Server
```bash
cd q2_frontend
python3 -m http.server 8000
```

Then visit `http://localhost:8000` in browser

#### Method 2: Using Node.js Server
```bash
cd q2_frontend
npx serve .
```

#### Method 3: Direct File Opening
Double-click `index.html` file to open in browser (Note: may have CORS issues)

### 3. Configure API Address

If backend runs on different port or address, modify `apiBaseUrl` in `app.js`:

```javascript
apiBaseUrl: 'http://localhost:8080/api/v1'
```

## Usage Guide

### Create Account
1. Click "Create Account" button
2. Enter account name and initial balance
3. Click "Create Account" to confirm

### Deposit Operation
1. Click "Deposit" button
2. Select account to deposit
3. Enter deposit amount
4. Click "Deposit" to confirm

### Withdraw Operation
1. Click "Withdraw" button
2. Select account to withdraw
3. Enter withdraw amount
4. Click "Withdraw" to confirm

### Transfer Operation
1. Click "Transfer" button
2. Select source and destination accounts
3. Enter transfer amount
4. Click "Transfer" to confirm

### View Transaction History
1. Click "Transaction History" button on account card
2. View complete transaction history for that account

## File Structure

```
q2_frontend/
├── index.html          # Main page
├── app.js              # Vue.js application logic
├── nginx.conf          # Nginx configuration
├── Dockerfile          # Docker configuration
└── README.md           # Documentation
```

## API Integration

Frontend communicates with backend through these API endpoints:

- `GET /api/v1/accounts` - Get all accounts
- `POST /api/v1/accounts` - Create new account
- `GET /api/v1/accounts/{id}` - Get specific account
- `POST /api/v1/accounts/{id}/deposit` - Deposit money
- `POST /api/v1/accounts/{id}/withdraw` - Withdraw money
- `POST /api/v1/accounts/{id}/transfer` - Transfer money
- `GET /api/v1/accounts/{id}/transactions` - Get transaction history

## Notes

1. **CORS Issues**: If opening HTML file directly, may encounter CORS issues. Recommend using local server.

2. **Backend Dependency**: Frontend completely depends on backend API, ensure backend service is running.

3. **Browser Compatibility**: Recommend using modern browsers (Chrome, Firefox, Safari, Edge).

## Troubleshooting

### Common Issues

1. **Cannot Load Accounts**
   - Check if backend service is running
   - Check if API address is correct
   - View browser console error messages

2. **CORS Errors**
   - Use local server instead of opening file directly
   - Check if backend has CORS middleware configured

3. **Operation Failed**
   - Check if input amount is valid
   - Ensure account has sufficient balance for withdraw or transfer
   - View detailed error notification messages

## Development

### Custom Styling
Add custom CSS in `<style>` tag in `index.html`:

```css
.custom-style {
    /* Your styles */
}
```

### Add New Features
1. Add new state variables in `data()` in `app.js`
2. Add new methods in `methods`
3. Add corresponding UI elements in `index.html`

### Modify API Address
Change `apiBaseUrl` variable in `app.js`:

```javascript
apiBaseUrl: 'http://your-api-server:port/api/v1'
```