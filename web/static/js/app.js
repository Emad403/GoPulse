// Basic JavaScript for the load tester UI
class LoadTesterApp {
    constructor() {
        this.isTestRunning = false;
        this.uploadedFunctionId = null;
        this.websocket = null;
        this.reconnectAttempts = 0;
        this.maxReconnectAttempts = 5;
        this.reconnectDelay = 1000;
        
        // Chart management
        this.charts = {};
        this.chartData = {
            responseTime: [],
            rps: [],
            successRate: []
        };
        this.maxDataPoints = 100; // Rolling window size
        
        this.initializeEventListeners();
        this.initializeWebSocket();
        this.initializeCharts();
    }

    initializeCharts() {
        // Initialize response time chart
        const responseTimeCtx = document.getElementById('response-time-chart');
        if (responseTimeCtx) {
            this.charts.responseTime = new Chart(responseTimeCtx, {
                type: 'line',
                data: {
                    labels: [],
                    datasets: [{
                        label: 'Response Time (ms)',
                        data: [],
                        borderColor: '#3498db',
                        backgroundColor: 'rgba(52, 152, 219, 0.1)',
                        borderWidth: 2,
                        fill: true,
                        tension: 0.4,
                        pointRadius: 2,
                        pointHoverRadius: 4
                    }]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    interaction: {
                        intersect: false,
                        mode: 'index'
                    },
                    plugins: {
                        legend: {
                            display: true,
                            position: 'top'
                        },
                        tooltip: {
                            callbacks: {
                                label: function(context) {
                                    return `Response Time: ${context.parsed.y.toFixed(2)}ms`;
                                }
                            }
                        },
                        zoom: {
                            zoom: {
                                wheel: {
                                    enabled: true,
                                },
                                pinch: {
                                    enabled: true
                                },
                                mode: 'x',
                            },
                            pan: {
                                enabled: true,
                                mode: 'x',
                            }
                        }
                    },
                    scales: {
                        x: {
                            type: 'time',
                            time: {
                                unit: 'second',
                                displayFormats: {
                                    second: 'HH:mm:ss'
                                }
                            },
                            title: {
                                display: true,
                                text: 'Time'
                            },
                            ticks: {
                                maxTicksLimit: 10
                            }
                        },
                        y: {
                            beginAtZero: true,
                            title: {
                                display: true,
                                text: 'Response Time (ms)'
                            },
                            ticks: {
                                callback: function(value) {
                                    return value + 'ms';
                                }
                            }
                        }
                    },
                    animation: {
                        duration: 300
                    },
                    elements: {
                        point: {
                            hoverBackgroundColor: '#3498db'
                        }
                    }
                }
            });
        }

        // Initialize RPS chart
        const rpsCtx = document.getElementById('rps-chart');
        if (rpsCtx) {
            this.charts.rps = new Chart(rpsCtx, {
                type: 'line',
                data: {
                    labels: [],
                    datasets: [{
                        label: 'Requests per Second',
                        data: [],
                        borderColor: '#27ae60',
                        backgroundColor: 'rgba(39, 174, 96, 0.1)',
                        borderWidth: 2,
                        fill: true,
                        tension: 0.4,
                        pointRadius: 2,
                        pointHoverRadius: 4
                    }]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    interaction: {
                        intersect: false,
                        mode: 'index'
                    },
                    plugins: {
                        legend: {
                            display: true,
                            position: 'top'
                        },
                        tooltip: {
                            callbacks: {
                                label: function(context) {
                                    return `RPS: ${context.parsed.y.toFixed(1)}`;
                                }
                            }
                        },
                        zoom: {
                            zoom: {
                                wheel: {
                                    enabled: true,
                                },
                                pinch: {
                                    enabled: true
                                },
                                mode: 'x',
                            },
                            pan: {
                                enabled: true,
                                mode: 'x',
                            }
                        }
                    },
                    scales: {
                        x: {
                            type: 'time',
                            time: {
                                unit: 'second',
                                displayFormats: {
                                    second: 'HH:mm:ss'
                                }
                            },
                            title: {
                                display: true,
                                text: 'Time'
                            },
                            ticks: {
                                maxTicksLimit: 10
                            }
                        },
                        y: {
                            beginAtZero: true,
                            title: {
                                display: true,
                                text: 'Requests per Second'
                            }
                        }
                    },
                    animation: {
                        duration: 300
                    }
                }
            });
        }

        // Initialize success rate chart
        const successRateCtx = document.getElementById('success-rate-chart');
        if (successRateCtx) {
            this.charts.successRate = new Chart(successRateCtx, {
                type: 'line',
                data: {
                    labels: [],
                    datasets: [{
                        label: 'Success Rate (%)',
                        data: [],
                        borderColor: '#f39c12',
                        backgroundColor: 'rgba(243, 156, 18, 0.1)',
                        borderWidth: 2,
                        fill: true,
                        tension: 0.4,
                        pointRadius: 2,
                        pointHoverRadius: 4
                    }]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    interaction: {
                        intersect: false,
                        mode: 'index'
                    },
                    plugins: {
                        legend: {
                            display: true,
                            position: 'top'
                        },
                        tooltip: {
                            callbacks: {
                                label: function(context) {
                                    return `Success Rate: ${context.parsed.y.toFixed(1)}%`;
                                }
                            }
                        },
                        zoom: {
                            zoom: {
                                wheel: {
                                    enabled: true,
                                },
                                pinch: {
                                    enabled: true
                                },
                                mode: 'x',
                            },
                            pan: {
                                enabled: true,
                                mode: 'x',
                            }
                        }
                    },
                    scales: {
                        x: {
                            type: 'time',
                            time: {
                                unit: 'second',
                                displayFormats: {
                                    second: 'HH:mm:ss'
                                }
                            },
                            title: {
                                display: true,
                                text: 'Time'
                            },
                            ticks: {
                                maxTicksLimit: 10
                            }
                        },
                        y: {
                            beginAtZero: true,
                            max: 100,
                            title: {
                                display: true,
                                text: 'Success Rate (%)'
                            },
                            ticks: {
                                callback: function(value) {
                                    return value + '%';
                                }
                            }
                        }
                    },
                    animation: {
                        duration: 300
                    }
                }
            });
        }
    }

    initializeEventListeners() {
        const startButton = document.getElementById('start-test');
        const stopButton = document.getElementById('stop-test');
        const uploadButton = document.getElementById('upload-function');
        const form = document.getElementById('test-config-form');

        form.addEventListener('submit', (e) => {
            e.preventDefault();
            this.startTest();
        });

        stopButton.addEventListener('click', () => {
            this.stopTest();
        });

        uploadButton.addEventListener('click', () => {
            this.uploadFunction();
        });

        // Test health endpoint and check status on load
        this.checkHealth();
        this.checkTestStatus();
    }

    initializeWebSocket() {
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsUrl = `${protocol}//${window.location.host}/ws`;
        
        try {
            this.updateConnectionStatus('connecting');
            this.websocket = new WebSocket(wsUrl);
            
            this.websocket.onopen = () => {
                console.log('WebSocket connected');
                this.updateConnectionStatus('connected');
                this.reconnectAttempts = 0;
            };
            
            this.websocket.onmessage = (event) => {
                try {
                    const data = JSON.parse(event.data);
                    this.handleWebSocketMessage(data);
                } catch (error) {
                    console.error('Failed to parse WebSocket message:', error);
                }
            };
            
            this.websocket.onclose = (event) => {
                console.log('WebSocket disconnected:', event.code, event.reason);
                this.updateConnectionStatus('disconnected');
                this.scheduleReconnect();
            };
            
            this.websocket.onerror = (error) => {
                console.error('WebSocket error:', error);
                this.updateConnectionStatus('disconnected');
            };
            
        } catch (error) {
            console.error('Failed to initialize WebSocket:', error);
            this.updateConnectionStatus('disconnected');
            this.scheduleReconnect();
        }
    }

    handleWebSocketMessage(data) {
        switch (data.type) {
            case 'metrics':
                this.updateMetrics(data.data);
                break;
            case 'status':
                this.handleStatusUpdate(data.data);
                break;
            case 'test_complete':
                this.handleTestComplete(data.data);
                break;
            case 'error':
                this.showNotification(data.message || 'Test error occurred', 'error');
                break;
            default:
                console.log('Unknown WebSocket message type:', data.type);
        }
    }

    handleStatusUpdate(status) {
        if (status.running !== this.isTestRunning) {
            this.isTestRunning = status.running;
            this.updateButtonStates();
            
            if (status.running) {
                this.updateStatus('Test is running');
                this.updateStatusIndicator('running');
            } else {
                this.updateStatus('Test stopped');
                this.updateStatusIndicator('stopped');
            }
        }
    }

    handleTestComplete(results) {
        this.isTestRunning = false;
        this.updateButtonStates();
        this.updateStatus('Test completed');
        this.updateStatusIndicator('completed');
        this.updateResults(results);
        this.showNotification('Load test completed!', 'success');
        // Keep charts visible to show final results
    }

    updateConnectionStatus(status) {
        const wsStatusElement = document.getElementById('ws-status');
        const wsTextElement = wsStatusElement?.nextElementSibling;
        
        if (wsStatusElement) {
            wsStatusElement.className = `connection-dot ${status}`;
        }
        
        if (wsTextElement) {
            const statusText = {
                'connected': 'WebSocket: Connected',
                'connecting': 'WebSocket: Connecting...',
                'disconnected': 'WebSocket: Disconnected'
            };
            wsTextElement.textContent = statusText[status] || 'WebSocket: Unknown';
        }
    }

    scheduleReconnect() {
        if (this.reconnectAttempts < this.maxReconnectAttempts) {
            this.reconnectAttempts++;
            const delay = this.reconnectDelay * Math.pow(2, this.reconnectAttempts - 1); // Exponential backoff
            
            console.log(`Scheduling WebSocket reconnect attempt ${this.reconnectAttempts} in ${delay}ms`);
            
            setTimeout(() => {
                if (!this.websocket || this.websocket.readyState === WebSocket.CLOSED) {
                    this.initializeWebSocket();
                }
            }, delay);
        } else {
            console.log('Max reconnection attempts reached');
            this.showNotification('WebSocket connection failed. Real-time updates disabled.', 'warning', 10000);
        }
    }

    closeWebSocket() {
        if (this.websocket) {
            this.websocket.close();
            this.websocket = null;
        }
    }

    async checkHealth() {
        try {
            const response = await fetch('/api/health');
            if (response.ok) {
                const data = await response.json();
                console.log('Health check:', data);
                this.updateStatus('Server is healthy and ready');
                this.updateStatusIndicator('ready');
            } else {
                throw new Error(`HTTP ${response.status}`);
            }
        } catch (error) {
            console.error('Health check failed:', error);
            this.updateStatus('Server connection failed - check if server is running', 'error');
            this.updateStatusIndicator('stopped');
        }
    }

    async checkTestStatus() {
        try {
            const response = await fetch('/api/test/status');
            if (response.ok) {
                const status = await response.json();
                if (status.running) {
                    this.isTestRunning = true;
                    this.updateButtonStates();
                    this.updateStatus('Test is currently running');
                    this.updateStatusIndicator('running');
                } else {
                    this.isTestRunning = false;
                    this.updateButtonStates();
                }
            }
        } catch (error) {
            console.error('Failed to check test status:', error);
        }
    }

    validateForm() {
        const form = document.getElementById('test-config-form');
        const formData = new FormData(form);
        const errors = [];

        // Clear previous validation errors
        this.clearValidationErrors();

        // Validate duration
        const duration = parseInt(formData.get('duration'));
        if (!duration || duration < 1) {
            errors.push('Duration must be at least 1 second');
            this.addValidationError('duration', 'Must be at least 1 second');
        }

        // Validate RPS
        const rps = parseInt(formData.get('requestsPerSecond'));
        if (!rps || rps < 1) {
            errors.push('Requests per second must be at least 1');
            this.addValidationError('rps', 'Must be at least 1');
        }

        // Validate URL
        const url = formData.get('targetURL');
        try {
            new URL(url);
        } catch {
            errors.push('Please enter a valid URL');
            this.addValidationError('target-url', 'Please enter a valid URL');
        }

        // Validate ramp-up parameters
        const rampUpSpeed = parseInt(formData.get('rampUpSpeed')) || 0;
        const rampUpInterval = parseInt(formData.get('rampUpInterval')) || 10;
        
        if (rampUpSpeed > 0 && rampUpInterval < 1) {
            errors.push('Ramp-up interval must be at least 1 second when using ramp-up');
            this.addValidationError('ramp-up-interval', 'Must be at least 1 second when using ramp-up');
        }

        // Validate metric interval
        const metricInterval = parseInt(formData.get('metricInterval'));
        if (!metricInterval || metricInterval < 1) {
            errors.push('Metric interval must be at least 1 second');
            this.addValidationError('metric-interval', 'Must be at least 1 second');
        }

        return errors;
    }

    clearValidationErrors() {
        const errorElements = document.querySelectorAll('.validation-error');
        errorElements.forEach(el => el.remove());
        
        const errorGroups = document.querySelectorAll('.form-group.error');
        errorGroups.forEach(group => group.classList.remove('error'));
    }

    addValidationError(fieldId, message) {
        const field = document.getElementById(fieldId);
        if (field) {
            const formGroup = field.closest('.form-group');
            if (formGroup) {
                formGroup.classList.add('error');
                
                const errorElement = document.createElement('span');
                errorElement.className = 'validation-error';
                errorElement.textContent = message;
                formGroup.appendChild(errorElement);
            }
        }
    }

    async startTest() {
        if (this.isTestRunning) return;

        // Validate form
        const errors = this.validateForm();
        if (errors.length > 0) {
            this.showNotification(`Please fix validation errors before starting test`, 'error');
            return;
        }

        const formData = new FormData(document.getElementById('test-config-form'));
        const config = {
            duration: parseInt(formData.get('duration')) * 1000000000, // Convert to nanoseconds
            requestsPerSecond: parseInt(formData.get('requestsPerSecond')),
            targetURL: formData.get('targetURL'),
            rampUpSpeed: parseInt(formData.get('rampUpSpeed')) || 0,
            rampUpInterval: (parseInt(formData.get('rampUpInterval')) || 10) * 1000000000, // Convert to nanoseconds
            metricInterval: (parseInt(formData.get('metricInterval')) || 5) * 1000000000 // Convert to nanoseconds
        };

        // Add custom function if uploaded
        if (this.uploadedFunctionId) {
            config.customFunction = this.uploadedFunctionId;
        }

        try {
            this.updateStatusIndicator('running');
            const response = await fetch('/api/test/start', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify(config)
            });

            if (response.ok) {
                this.isTestRunning = true;
                this.updateButtonStates();
                this.updateStatus('Test started successfully');
                this.showNotification('Load test started successfully!', 'success');
                this.showResultsSection(false);
                this.showChartsSection(true);
                this.clearChartData();
            } else {
                const error = await response.json();
                const errorMessage = this.handleApiError(error, 'Failed to start test');
                this.updateStatus(errorMessage, 'error');
                this.updateStatusIndicator('ready');
            }
        } catch (error) {
            console.error('Start test error:', error);
            this.showNotification('Failed to start test: Network error', 'error');
            this.updateStatus('Failed to start test: Network error', 'error');
            this.updateStatusIndicator('ready');
        }
    }

    async stopTest() {
        if (!this.isTestRunning) return;

        try {
            const response = await fetch('/api/test/stop', {
                method: 'POST'
            });

            if (response.ok) {
                this.isTestRunning = false;
                this.updateButtonStates();
                this.updateStatus('Test stopped');
                this.updateStatusIndicator('stopped');
                
                // Get final results
                setTimeout(() => this.fetchResults(), 1000);
            } else {
                const error = await response.json();
                this.updateStatus(`Failed to stop test: ${error.error}`, 'error');
            }
        } catch (error) {
            console.error('Stop test error:', error);
            this.updateStatus('Failed to stop test: Network error', 'error');
        }
    }

    async fetchResults() {
        try {
            const response = await fetch('/api/test/results');
            if (response.ok) {
                const results = await response.json();
                this.updateResults(results);
                this.updateStatusIndicator('completed');
            }
        } catch (error) {
            console.error('Failed to fetch results:', error);
        }
    }

    updateButtonStates() {
        const startButton = document.getElementById('start-test');
        const stopButton = document.getElementById('stop-test');

        startButton.disabled = this.isTestRunning;
        stopButton.disabled = !this.isTestRunning;
    }

    updateStatus(message, type = 'info') {
        const statusText = document.querySelector('.status-text');
        if (statusText) {
            statusText.textContent = message;
        }
    }

    updateStatusIndicator(status) {
        const statusDot = document.querySelector('.status-dot');
        if (statusDot) {
            statusDot.className = `status-dot ${status}`;
        }
    }

    showResultsSection(show) {
        const resultsSection = document.getElementById('results-section');
        if (resultsSection) {
            resultsSection.style.display = show ? 'block' : 'none';
        }
    }

    updateMetrics(metrics) {
        // Update real-time metrics display
        const elements = {
            'current-rps': this.formatNumber(metrics.currentRPS || 0, 1),
            'success-rate': `${this.formatNumber((metrics.successRate || 0) * 100, 1)}%`,
            'avg-response-time': this.formatDuration(metrics.avgResponseTime || 0),
            'request-count': this.formatNumber(metrics.requestCount || 0, 0)
        };

        Object.entries(elements).forEach(([id, value]) => {
            const element = document.getElementById(id);
            if (element) {
                element.textContent = value;
                // Add animation class for visual feedback
                element.classList.add('updated');
                setTimeout(() => element.classList.remove('updated'), 300);
            }
        });

        // Update charts with new data
        this.updateCharts(metrics);
    }

    updateCharts(metrics) {
        const timestamp = new Date();
        
        // Convert nanoseconds to milliseconds for response time
        const responseTimeMs = (metrics.avgResponseTime || 0) / 1000000;
        const currentRPS = metrics.currentRPS || 0;
        const successRatePercent = (metrics.successRate || 0) * 100;

        // Add new data points
        this.addChartDataPoint('responseTime', timestamp, responseTimeMs);
        this.addChartDataPoint('rps', timestamp, currentRPS);
        this.addChartDataPoint('successRate', timestamp, successRatePercent);

        // Update all charts
        this.updateChart('responseTime');
        this.updateChart('rps');
        this.updateChart('successRate');
    }

    addChartDataPoint(chartType, timestamp, value) {
        // Add new data point
        this.chartData[chartType].push({
            x: timestamp,
            y: value
        });

        // Maintain rolling window - remove old data points
        if (this.chartData[chartType].length > this.maxDataPoints) {
            this.chartData[chartType].shift();
        }
    }

    updateChart(chartType) {
        const chart = this.charts[chartType];
        if (!chart) return;

        // Update chart data
        chart.data.datasets[0].data = [...this.chartData[chartType]];
        
        // Update labels (timestamps)
        chart.data.labels = this.chartData[chartType].map(point => point.x);

        // Update the chart
        chart.update('none'); // Use 'none' mode for better performance
    }

    showChartsSection(show) {
        const chartsSection = document.getElementById('charts-section');
        if (chartsSection) {
            chartsSection.style.display = show ? 'block' : 'none';
        }
    }

    clearChartData() {
        // Clear all chart data
        this.chartData.responseTime = [];
        this.chartData.rps = [];
        this.chartData.successRate = [];

        // Update all charts to clear them
        Object.keys(this.charts).forEach(chartType => {
            const chart = this.charts[chartType];
            if (chart) {
                chart.data.datasets[0].data = [];
                chart.data.labels = [];
                chart.update();
            }
        });
    }

    resizeCharts() {
        // Resize all charts (useful for responsive design)
        Object.values(this.charts).forEach(chart => {
            if (chart) {
                chart.resize();
            }
        });
    }

    resetChartZoom(chartType) {
        const chart = this.charts[chartType];
        if (chart && chart.resetZoom) {
            chart.resetZoom();
        }
    }

    formatNumber(num, decimals = 0) {
        return Number(num).toFixed(decimals);
    }

    formatDuration(nanoseconds) {
        if (!nanoseconds) return '0ms';
        
        const milliseconds = nanoseconds / 1000000;
        if (milliseconds < 1000) {
            return `${milliseconds.toFixed(0)}ms`;
        } else {
            return `${(milliseconds / 1000).toFixed(2)}s`;
        }
    }

    updateResults(results) {
        // Update final test results
        const elements = {
            'total-requests': this.formatNumber(results.totalRequests || 0, 0),
            'overall-success-rate': `${this.formatNumber((results.successRate || 0) * 100, 1)}%`,
            'overall-avg-response': this.formatDuration(results.avgResponseTime || 0),
            'min-response-time': this.formatDuration(results.minResponseTime || 0),
            'max-response-time': this.formatDuration(results.maxResponseTime || 0),
            'test-duration': this.formatTestDuration(results.duration || 0)
        };

        Object.entries(elements).forEach(([id, value]) => {
            const element = document.getElementById(id);
            if (element) {
                element.textContent = value;
            }
        });

        this.showResultsSection(true);
    }

    formatTestDuration(nanoseconds) {
        if (!nanoseconds) return '0s';
        
        const seconds = nanoseconds / 1000000000;
        if (seconds < 60) {
            return `${seconds.toFixed(1)}s`;
        } else {
            const minutes = Math.floor(seconds / 60);
            const remainingSeconds = seconds % 60;
            return `${minutes}m ${remainingSeconds.toFixed(0)}s`;
        }
    }

    updateUploadStatus(message, type = 'info') {
        const uploadStatusElement = document.getElementById('upload-status');
        uploadStatusElement.className = `upload-status ${type}`;
        uploadStatusElement.textContent = message;
        uploadStatusElement.style.display = 'block';
        
        // Hide after 5 seconds
        setTimeout(() => {
            uploadStatusElement.style.display = 'none';
        }, 5000);
    }
}

    async uploadFunction() {
        const fileInput = document.getElementById('custom-function');
        const file = fileInput.files[0];

        if (!file) {
            this.updateUploadStatus('Please select a Go file to upload', 'error');
            return;
        }

        if (!file.name.endsWith('.go')) {
            this.updateUploadStatus('Please select a valid Go file (.go extension)', 'error');
            return;
        }

        // Check file size (limit to 1MB)
        if (file.size > 1024 * 1024) {
            this.updateUploadStatus('File size must be less than 1MB', 'error');
            return;
        }

        const formData = new FormData();
        formData.append('function', file);

        try {
            this.updateUploadStatus('Uploading and compiling function...', 'info');
            
            const response = await fetch('/api/upload/function', {
                method: 'POST',
                body: formData
            });

            if (response.ok) {
                const result = await response.json();
                this.updateUploadStatus(`Function uploaded successfully: ${result.filename || file.name}`, 'success');
                this.uploadedFunctionId = result.functionId || result.filename;
            } else {
                const error = await response.json();
                this.updateUploadStatus(`Failed to upload function: ${error.error || 'Unknown error'}`, 'error');
            }
        } catch (error) {
            console.error('Upload function error:', error);
            this.updateUploadStatus('Failed to upload function: Network error', 'error');
        }
    }

    showNotification(message, type = 'info', duration = 5000) {
        // Create notification element if it doesn't exist
        let notification = document.getElementById('notification');
        if (!notification) {
            notification = document.createElement('div');
            notification.id = 'notification';
            notification.className = 'notification';
            document.body.appendChild(notification);
        }

        notification.className = `notification ${type} show`;
        notification.textContent = message;

        // Auto-hide after duration
        setTimeout(() => {
            notification.classList.remove('show');
        }, duration);
    }

    handleApiError(error, defaultMessage = 'An error occurred') {
        let message = defaultMessage;
        
        if (error.error) {
            message = error.error;
        } else if (error.message) {
            message = error.message;
        }

        this.showNotification(message, 'error');
        return message;
    }
}

// Global app instance for chart controls
let app;

// Initialize the app when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    app = new LoadTesterApp();
    
    // Handle window resize for responsive charts
    window.addEventListener('resize', () => {
        app.resizeCharts();
    });
    
    // Cleanup on page unload
    window.addEventListener('beforeunload', () => {
        app.closeWebSocket();
    });
});