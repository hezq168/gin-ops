<template>
  <div class="terminal-container">
    <!-- 工具栏 -->
    <div class="terminal-toolbar" v-if="showToolbar">
      <el-select 
        v-model="selectedContainer" 
        placeholder="选择容器" 
        size="small" 
        style="width: 150px"
        :loading="loadingContainers"
        @change="reconnect"
      >
        <el-option 
          v-for="container in containers" 
          :key="container" 
          :label="container" 
          :value="container" 
        />
      </el-select>
      
      <el-select 
        v-model="selectedShell" 
        placeholder="选择 Shell" 
        size="small" 
        style="width: 120px" 
        @change="reconnect"
      >
        <el-option label="/bin/sh" value="/bin/sh" />
        <el-option label="/bin/bash" value="/bin/bash" />
        <el-option label="/bin/ash" value="/bin/ash" />
        <el-option label="/bin/zsh" value="/bin/zsh" />
      </el-select>
      
      <el-button size="small" @click="reconnect" :loading="connecting">重新连接</el-button>
    </div>
    
    <div ref="terminalRef" class="terminal"></div>
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount, watch } from 'vue'
import { Terminal } from 'xterm'
import { FitAddon } from 'xterm-addon-fit'
import { ElMessage } from 'element-plus'
import 'xterm/css/xterm.css'

const props = defineProps({
  wsUrl: {
    type: String,
    required: true
  },
  showToolbar: {
    type: Boolean,
    default: true
  },
  // Pod 信息（用于获取容器列表）
  podInfo: {
    type: Object,
    default: null
  }
})

const terminalRef = ref(null)
const selectedContainer = ref('')
const selectedShell = ref('/bin/sh')
const connecting = ref(false)
const loadingContainers = ref(false)
const containers = ref([])

let terminal = null
let fitAddon = null
let websocket = null
let onDataDisposable = null

// 初始化容器列表
const initContainers = () => {
  if (props.podInfo && props.podInfo.containerNames && props.podInfo.containerNames.length > 0) {
    containers.value = props.podInfo.containerNames
    selectedContainer.value = containers.value[0]
  } else {
    // 如果没有提供容器列表，使用默认值
    containers.value = ['default']
    selectedContainer.value = 'default'
  }
}

const getWsUrlWithParams = () => {
  const url = new URL(props.wsUrl, window.location.origin)
  url.searchParams.set('command', selectedShell.value)
  if (selectedContainer.value && selectedContainer.value !== 'default') {
    url.searchParams.set('container', selectedContainer.value)
  }
  return url.toString()
}

const initTerminal = () => {
  terminal = new Terminal({
    cursorBlink: true,
    fontSize: 14,
    fontFamily: 'Monaco, Menlo, "Courier New", monospace',
    theme: {
      background: '#1e1e1e',
      foreground: '#d4d4d4',
      cursor: '#d4d4d4',
      selection: '#3a3d41'
    }
  })

  fitAddon = new FitAddon()
  terminal.loadAddon(fitAddon)

  terminal.open(terminalRef.value)
  fitAddon.fit()

  // 窗口大小改变时调整终端大小
  window.addEventListener('resize', handleResize)
  
  // 初始化容器列表
  initContainers()
  
  // 连接 WebSocket
  connectWebSocket()
}

const connectWebSocket = () => {
  connecting.value = true
  
  // 清理旧的 WebSocket 和事件监听
  if (websocket) {
    websocket.close()
    websocket = null
  }
  
  // 清理旧的数据监听器
  if (onDataDisposable) {
    onDataDisposable.dispose()
    onDataDisposable = null
  }

  const wsUrl = getWsUrlWithParams()
  // console.log('连接 WebSocket:', wsUrl)
  websocket = new WebSocket(wsUrl)
  websocket.binaryType = 'arraybuffer'

  websocket.onopen = () => {
    connecting.value = false
    terminal.writeln('\x1b[32m✓ 终端连接成功\x1b[0m\n')
    terminal.focus()
    
    // 监听终端输入，发送到 WebSocket（保存引用以便清理）
    onDataDisposable = terminal.onData((data) => {
      if (websocket && websocket.readyState === WebSocket.OPEN) {
        websocket.send(data)
      }
    })
  }

  websocket.onmessage = (event) => {
    terminal.write(new Uint8Array(event.data))
  }

  websocket.onerror = (error) => {
    connecting.value = false
    console.error('WebSocket 错误:', error)
    terminal.writeln('\x1b[31m✗ 连接错误\x1b[0m\n')
  }

  websocket.onclose = () => {
    terminal.writeln('\n\x1b[31m✗ 连接已断开\x1b[0m')
  }
}

const reconnect = () => {
  // 完全清空终端显示
  terminal.clear()
  terminal.reset()
  
  terminal.writeln('\x1b[33m⟳ 正在重新连接...\x1b[0m\n')
  connectWebSocket()
}

const handleResize = () => {
  if (fitAddon) {
    fitAddon.fit()
  }
}

// 监听 podInfo 变化
watch(() => props.podInfo, (newVal) => {
  if (newVal && newVal.containerNames && newVal.containerNames.length > 0) {
    containers.value = newVal.containerNames
    if (!selectedContainer.value || !containers.value.includes(selectedContainer.value)) {
      selectedContainer.value = containers.value[0]
    }
  }
}, { immediate: true })

onMounted(() => {
  initTerminal()
})

onBeforeUnmount(() => {
  // 清理事件监听器
  if (onDataDisposable) {
    onDataDisposable.dispose()
  }
  
  if (websocket) {
    websocket.close()
  }
  if (terminal) {
    terminal.dispose()
  }
  window.removeEventListener('resize', handleResize)
})
</script>

<style scoped>
.terminal-container {
  height: 500px;
  display: flex;
  flex-direction: column;
  background: #1e1e1e;
  border-radius: 4px;
  overflow: hidden;
}

.terminal-toolbar {
  padding: 8px 12px;
  background: #2d2d2d;
  border-bottom: 1px solid #3e3e3e;
  display: flex;
  gap: 8px;
  align-items: center;
}

.terminal {
  flex: 1;
  padding: 8px;
  overflow: hidden;
}
</style>