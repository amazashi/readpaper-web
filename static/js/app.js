// 全局变量
let documents = [];
let currentFilter = 'all';

// 扫描目录
async function scanDirectory() {
    const pathInput = document.getElementById('scanPath');
    const path = pathInput.value.trim();
    
    if (!path) {
        showMessage('请输入目录路径', 'error');
        return;
    }
    
    try {
        showMessage('正在扫描目录...', 'loading');
        
        const response = await fetch('/api/scan', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ path: path })
        });
        
        const data = await response.json();
        
        if (response.ok) {
            documents = data.documents || [];
            showMessage(`扫描完成，找到 ${data.count} 个文献`, 'success');
            renderDocuments();
        } else {
            showMessage(data.error || '扫描失败', 'error');
        }
    } catch (error) {
        showMessage('网络错误: ' + error.message, 'error');
    }
}

// 获取文献列表
async function loadDocuments() {
    try {
        const response = await fetch('/api/documents');
        const data = await response.json();
        
        if (response.ok) {
            documents = data;
            renderDocuments();
        } else {
            showMessage(data.error || '获取文献列表失败', 'error');
        }
    } catch (error) {
        showMessage('网络错误: ' + error.message, 'error');
    }
}

// 渲染文献列表
function renderDocuments() {
    const container = document.getElementById('documentList');
    
    if (!documents || documents.length === 0) {
        container.innerHTML = '<div class="loading">暂无文献数据，请先扫描目录</div>';
        return;
    }
    
    // 根据当前筛选条件过滤文献
    let filteredDocs = documents;
    if (currentFilter === 'completed') {
        filteredDocs = documents.filter(doc => doc.status === '解析完成');
    } else if (currentFilter === 'processing') {
        filteredDocs = documents.filter(doc => doc.status === '解析中');
    }
    
    const html = filteredDocs.map(doc => createDocumentItem(doc)).join('');
    container.innerHTML = html;
}

// 创建文献项HTML
function createDocumentItem(doc) {
    const statusClass = getStatusClass(doc.status);
    const lastOpened = formatDate(doc.last_opened);
    
    return `
        <div class="document-item">
            <div class="document-header">
                <div class="document-name">${doc.name}</div>
                <div class="document-info">
                    <div class="document-status">
                        <span class="status-badge ${statusClass}">${doc.status}</span>
                    </div>
                    <div class="document-time">${lastOpened}</div>
                </div>
            </div>
            <div class="document-actions">
                <button class="action-btn-small" onclick="viewDocument('${doc.name}')">
                    状态
                </button>
                <button class="action-btn-small primary" onclick="readDocument('${doc.name}')">
                    上次打开时间
                </button>
            </div>
        </div>
    `;
}

// 获取状态样式类
function getStatusClass(status) {
    switch (status) {
        case '解析完成':
            return 'status-completed';
        case '解析中':
            return 'status-processing';
        case '未开始':
        default:
            return 'status-pending';
    }
}

// 格式化日期
function formatDate(dateString) {
    if (!dateString) return '未知';
    
    const date = new Date(dateString);
    const now = new Date();
    const diff = now - date;
    
    // 如果是今天
    if (diff < 24 * 60 * 60 * 1000 && date.getDate() === now.getDate()) {
        return date.toLocaleTimeString('zh-CN', { 
            hour: '2-digit', 
            minute: '2-digit' 
        });
    }
    
    // 如果是本年
    if (date.getFullYear() === now.getFullYear()) {
        return date.toLocaleDateString('zh-CN', { 
            month: '2-digit', 
            day: '2-digit' 
        });
    }
    
    // 其他情况显示完整日期
    return date.toLocaleDateString('zh-CN');
}

// 查看文献详情
function viewDocument(name) {
    // 这里可以显示文献的详细信息
    alert(`查看文献: ${name}`);
}

// 阅读文献
function readDocument(name) {
    window.location.href = `/reader/${encodeURIComponent(name)}`;
}

// 刷新列表
function refreshList() {
    currentFilter = 'processing';
    renderDocuments();
}

// 显示已完成
function showCompleted() {
    currentFilter = 'completed';
    renderDocuments();
}

// 显示消息
function showMessage(message, type = 'info') {
    // 移除现有消息
    const existingMessage = document.querySelector('.message');
    if (existingMessage) {
        existingMessage.remove();
    }
    
    // 创建新消息
    const messageDiv = document.createElement('div');
    messageDiv.className = `message ${type}`;
    messageDiv.textContent = message;
    
    // 插入到容器顶部
    const container = document.querySelector('.container');
    container.insertBefore(messageDiv, container.firstChild);
    
    // 3秒后自动移除（除了加载消息）
    if (type !== 'loading') {
        setTimeout(() => {
            if (messageDiv.parentNode) {
                messageDiv.remove();
            }
        }, 3000);
    }
}

// 页面加载完成后的初始化
document.addEventListener('DOMContentLoaded', function() {
    // 尝试加载已有的文献列表
    loadDocuments();
    
    // 绑定回车键事件
    const pathInput = document.getElementById('scanPath');
    if (pathInput) {
        pathInput.addEventListener('keypress', function(e) {
            if (e.key === 'Enter') {
                scanDirectory();
            }
        });
    }
});

// 添加消息样式到CSS（如果还没有的话）
const messageStyles = `
.message {
    padding: 12px 15px;
    border-radius: 6px;
    margin-bottom: 15px;
    font-size: 14px;
}

.message.loading {
    background: #cce5ff;
    color: #004085;
    border: 1px solid #b3d7ff;
}

.message.success {
    background: #d4edda;
    color: #155724;
    border: 1px solid #c3e6cb;
}

.message.error {
    background: #f8d7da;
    color: #721c24;
    border: 1px solid #f5c6cb;
}

.message.info {
    background: #d1ecf1;
    color: #0c5460;
    border: 1px solid #bee5eb;
}
`;

// 动态添加样式
const styleSheet = document.createElement('style');
styleSheet.textContent = messageStyles;
document.head.appendChild(styleSheet);