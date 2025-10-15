const { createApp } = Vue;

createApp({
    data() {
        return {
            // API 基礎 URL
            apiBaseUrl: '/api/v1',
            
            // 帳戶數據
            accounts: [],
            
            // 模態框狀態
            showCreateAccountModal: false,
            showDepositModal: false,
            showWithdrawModal: false,
            showTransferModal: false,
            showTransactionsModal: false,
            
            // 表單數據
            newAccount: {
                name: '',
                balance: 0
            },
            depositData: {
                accountId: '',
                amount: 0
            },
            withdrawData: {
                accountId: '',
                amount: 0
            },
            transferData: {
                fromAccountId: '',
                toAccountId: '',
                amount: 0
            },
            
            // 交易記錄
            transactions: [],
            currentAccountId: '',
            
            // 狀態
            loading: false,
            notifications: []
        }
    },
    
    mounted() {
        this.loadAccounts();
    },
    
    methods: {
        // API 請求方法
        async apiRequest(url, options = {}) {
            try {
                const response = await fetch(`${this.apiBaseUrl}${url}`, {
                    headers: {
                        'Content-Type': 'application/json',
                        ...options.headers
                    },
                    ...options
                });
                
                const data = await response.json();
                
                if (!response.ok) {
                    throw new Error(data.error || `HTTP ${response.status}`);
                }
                
                return data;
            } catch (error) {
                console.error('API 請求錯誤:', error);
                throw error;
            }
        },
        
        // 載入所有帳戶
        async loadAccounts() {
            try {
                this.loading = true;
                const response = await this.apiRequest('/accounts');
                this.accounts = response.data.accounts || [];
            } catch (error) {
                this.showNotification('載入帳戶失敗: ' + error.message, 'error');
            } finally {
                this.loading = false;
            }
        },
        
        // 創建帳戶
        async createAccount() {
            try {
                this.loading = true;
                const response = await this.apiRequest('/accounts', {
                    method: 'POST',
                    body: JSON.stringify(this.newAccount)
                });
                
                this.showNotification('帳戶創建成功!', 'success');
                this.showCreateAccountModal = false;
                this.newAccount = { name: '', balance: 0 };
                await this.loadAccounts();
            } catch (error) {
                this.showNotification('創建帳戶失敗: ' + error.message, 'error');
            } finally {
                this.loading = false;
            }
        },
        
        // 存款
        async deposit() {
            try {
                this.loading = true;
                await this.apiRequest(`/accounts/${this.depositData.accountId}/deposit`, {
                    method: 'POST',
                    body: JSON.stringify({ amount: parseFloat(this.depositData.amount) })
                });
                
                this.showNotification('存款成功!', 'success');
                this.showDepositModal = false;
                this.depositData = { accountId: '', amount: 0 };
                await this.loadAccounts();
            } catch (error) {
                this.showNotification('存款失敗: ' + error.message, 'error');
            } finally {
                this.loading = false;
            }
        },
        
        // 提款
        async withdraw() {
            try {
                this.loading = true;
                await this.apiRequest(`/accounts/${this.withdrawData.accountId}/withdraw`, {
                    method: 'POST',
                    body: JSON.stringify({ amount: parseFloat(this.withdrawData.amount) })
                });
                
                this.showNotification('提款成功!', 'success');
                this.showWithdrawModal = false;
                this.withdrawData = { accountId: '', amount: 0 };
                await this.loadAccounts();
            } catch (error) {
                this.showNotification('提款失敗: ' + error.message, 'error');
            } finally {
                this.loading = false;
            }
        },
        
        // 轉帳
        async transfer() {
            if (this.transferData.fromAccountId === this.transferData.toAccountId) {
                this.showNotification('轉出和轉入帳戶不能相同', 'error');
                return;
            }
            
            try {
                this.loading = true;
                await this.apiRequest(`/accounts/${this.transferData.fromAccountId}/transfer`, {
                    method: 'POST',
                    body: JSON.stringify({
                        to_id: this.transferData.toAccountId,
                        amount: parseFloat(this.transferData.amount)
                    })
                });
                
                this.showNotification('轉帳成功!', 'success');
                this.showTransferModal = false;
                this.transferData = { fromAccountId: '', toAccountId: '', amount: 0 };
                await this.loadAccounts();
            } catch (error) {
                this.showNotification('轉帳失敗: ' + error.message, 'error');
            } finally {
                this.loading = false;
            }
        },
        
        // 查看交易記錄
        async viewTransactions(accountId) {
            try {
                this.loading = true;
                const response = await this.apiRequest(`/accounts/${accountId}/transactions`);
                this.transactions = response.data.transactions || [];
                this.currentAccountId = accountId;
                this.showTransactionsModal = true;
            } catch (error) {
                this.showNotification('載入交易記錄失敗: ' + error.message, 'error');
            } finally {
                this.loading = false;
            }
        },
        
        // 工具方法
        getTransactionTypeText(type) {
            const typeMap = {
                'deposit': '存款',
                'withdraw': '提款',
                'transfer': '轉帳'
            };
            return typeMap[type] || type;
        },
        
        getTransactionAmountText(type, amount) {
            if (type === 'deposit') {
                return `+$${amount.toFixed(2)}`;
            } else if (type === 'withdraw') {
                return `-$${amount.toFixed(2)}`;
            } else if (type === 'transfer') {
                return `$${amount.toFixed(2)}`;
            }
            return `$${amount.toFixed(2)}`;
        },
        
        getTransactionAmountClass(type) {
            if (type === 'deposit') {
                return 'text-success';
            } else if (type === 'withdraw') {
                return 'text-danger';
            } else if (type === 'transfer') {
                return 'text-warning';
            }
            return '';
        },
        
        getAccountName(accountId) {
            const account = this.accounts.find(acc => acc.id === accountId);
            return account ? account.name : accountId;
        },
        
        formatDate(timestamp) {
            return new Date(timestamp).toLocaleString('zh-TW');
        },
        
        // 通知系統
        showNotification(message, type = 'success') {
            const notification = {
                message,
                type,
                id: Date.now()
            };
            this.notifications.push(notification);
            
            // 3秒後自動移除通知
            setTimeout(() => {
                this.removeNotification(this.notifications.indexOf(notification));
            }, 3000);
        },
        
        removeNotification(index) {
            if (index >= 0 && index < this.notifications.length) {
                this.notifications.splice(index, 1);
            }
        },
        
        // 關閉所有模態框
        closeAllModals() {
            this.showCreateAccountModal = false;
            this.showDepositModal = false;
            this.showWithdrawModal = false;
            this.showTransferModal = false;
            this.showTransactionsModal = false;
        }
    }
}).mount('#app');
