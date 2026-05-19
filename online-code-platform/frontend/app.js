const defaultCodes = {
    python: `# Python 示例
print("Hello, World!")

for i in range(5):
    print(f"Count: {i}")`,
    
    javascript: `// JavaScript 示例
console.log("Hello, World!");

for (let i = 0; i < 5; i++) {
    console.log(\`Count: \${i}\`);
}`,
    
    java: `// Java 示例
public class Main {
    public static void main(String[] args) {
        System.out.println("Hello, World!");
        
        for (int i = 0; i < 5; i++) {
            System.out.println("Count: " + i);
        }
    }
}`
};

class CodeEditor {
    constructor() {
        this.ws = null;
        this.sandboxId = null;
        this.currentLanguage = 'python';
        
        this.initCodeMirror();
        this.initEventListeners();
        this.connectWebSocket();
    }

    initCodeMirror() {
        this.editor = CodeMirror.fromTextArea(
            document.getElementById('code-editor'),
            {
                lineNumbers: true,
                mode: 'python',
                theme: 'dracula',
                indentUnit: 4,
                tabSize: 4,
                indentWithTabs: false,
                autoCloseBrackets: true,
                matchBrackets: true
            }
        );
        
        this.editor.setValue(defaultCodes.python);
    }

    initEventListeners() {
        const languageSelect = document.getElementById('language-select');
        languageSelect.addEventListener('change', (e) => {
            this.changeLanguage(e.target.value);
        });

        const runBtn = document.getElementById('run-btn');
        runBtn.addEventListener('click', () => {
            this.executeCode();
        });

        document.getElementById('clear-btn').addEventListener('click', () => {
            this.clearOutput();
        });

        document.addEventListener('keydown', (e) => {
            if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
                e.preventDefault();
                this.executeCode();
            }
        });

        this.editor.on('change', () => {
            this.sendUpdate('updateCode', this.editor.getValue());
        });
    }

    changeLanguage(language) {
        this.currentLanguage = language;
        
        const modeMap = {
            python: 'python',
            javascript: 'javascript',
            java: 'text/x-java'
        };
        
        this.editor.setOption('mode', modeMap[language]);
        
        if (!this.editor.getValue().trim() || defaultCodes[this.editor.getValue().trim()]) {
            this.editor.setValue(defaultCodes[language]);
        }
        
        this.sendUpdate('updateLanguage', language);
    }

    connectWebSocket() {
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsUrl = `${protocol}//${window.location.host}/ws`;
        
        this.ws = new WebSocket(wsUrl);
        
        this.ws.onopen = () => {
            this.updateStatus('connected', '已连接');
            this.logOutput('info', 'WebSocket 连接成功');
        };

        this.ws.onmessage = (event) => {
            const message = JSON.parse(event.data);
            this.handleMessage(message);
        };

        this.ws.onclose = () => {
            this.updateStatus('disconnected', '已断开');
            this.logOutput('info', '连接已断开，3秒后重试...');
            setTimeout(() => this.connectWebSocket(), 3000);
        };

        this.ws.onerror = (error) => {
            this.logOutput('stderr', 'WebSocket 错误');
        };
    }

    handleMessage(message) {
        switch (message.type) {
            case 'connected':
                this.sandboxId = message.data.sandboxId;
                document.getElementById('sandbox-id').textContent = `沙盒 ID: ${this.sandboxId.substring(0, 8)}...`;
                this.logOutput('success', `沙盒已创建: ${this.sandboxId}`);
                break;

            case 'executionStart':
                this.updateStatus('executing', '执行中...');
                document.getElementById('run-btn').disabled = true;
                this.clearOutput();
                this.logOutput('info', '代码执行中...');
                break;

            case 'executionResult':
                document.getElementById('run-btn').disabled = false;
                this.updateStatus('connected', '已连接');
                
                const result = message.data;
                if (result.stdout) {
                    this.logOutput('stdout', result.stdout);
                }
                if (result.stderr) {
                    this.logOutput('stderr', result.stderr);
                }
                this.logOutput('info', `执行完成 - 退出码: ${result.exitCode}, 耗时: ${result.duration}`);
                break;

            case 'error':
                document.getElementById('run-btn').disabled = false;
                this.updateStatus('connected', '已连接');
                this.logOutput('stderr', `错误: ${message.error}`);
                break;
        }
    }

    executeCode() {
        if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
            this.logOutput('stderr', '未连接到服务器');
            return;
        }

        const code = this.editor.getValue();
        if (!code.trim()) {
            this.logOutput('stderr', '请输入代码');
            return;
        }

        this.ws.send(JSON.stringify({
            type: 'execute',
            code: code,
            language: this.currentLanguage
        }));
    }

    sendUpdate(type, value) {
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify({
                type: type,
                [type === 'updateCode' ? 'code' : 'language']: value
            }));
        }
    }

    logOutput(type, text) {
        const output = document.getElementById('output');
        const line = document.createElement('div');
        line.className = type;
        line.textContent = text;
        output.appendChild(line);
        output.scrollTop = output.scrollHeight;
    }

    clearOutput() {
        document.getElementById('output').innerHTML = '';
    }

    updateStatus(className, text) {
        const status = document.getElementById('status');
        status.className = `status ${className}`;
        status.textContent = text;
    }
}

document.addEventListener('DOMContentLoaded', () => {
    new CodeEditor();
});
