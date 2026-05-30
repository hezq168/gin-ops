<template>
  <div class="monaco-editor-container" ref="editorContainer"></div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch, nextTick } from 'vue'
import * as monaco from 'monaco-editor'
import loader from '@monaco-editor/loader'

const props = defineProps({
  modelValue: {
    type: String,
    default: ''
  },
  language: {
    type: String,
    default: 'yaml'
  },
  readOnly: {
    type: Boolean,
    default: false
  },
  theme: {
    type: String,
    default: 'vs-dark'
  },
  minimap: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['update:modelValue'])

const editorContainer = ref(null)
let editor = null
let monacoInstance = null

onMounted(async () => {
  // 等待 DOM 更新完成
  await nextTick()
  
  // 检查容器是否存在
  if (!editorContainer.value) {
    console.error('Monaco Editor: 容器元素未找到')
    return
  }

  try {
    // 使用本地 monaco 而不是 CDN（更稳定）
    loader.config({
      monaco
    })
    
    monacoInstance = await loader.init()
    
    // 创建编辑器实例
    editor = monacoInstance.editor.create(editorContainer.value, {
      value: props.modelValue,
      language: props.language,
      theme: props.theme,
      readOnly: props.readOnly,
      automaticLayout: true,
      minimap: { enabled: props.minimap },
      fontSize: 13,
      fontFamily: 'Consolas, Monaco, "Courier New", monospace',
      lineNumbers: 'on',
      roundedSelection: false,
      scrollBeyondLastLine: false,
      renderWhitespace: 'selection',
      tabSize: 2,
      formatOnPaste: true,
      formatOnType: true,
      suggestOnTriggerCharacters: true,
      acceptSuggestionOnEnter: 'on',
      wordWrap: 'on',
      scrollbar: {
        vertical: 'auto',
        horizontal: 'auto'
      },
      padding: {
        top: 10,
        bottom: 10
      }
    })
    
    // 监听内容变化
    editor.onDidChangeModelContent(() => {
      emit('update:modelValue', editor.getValue())
    })
  } catch (error) {
    console.error('Monaco Editor 加载失败:', error)
  }
})

onUnmounted(() => {
  if (editor) {
    editor.dispose()
    editor = null
  }
})

watch(() => props.modelValue, (newValue) => {
  if (editor && newValue !== editor.getValue()) {
    editor.setValue(newValue)
  }
})

watch(() => props.readOnly, (newValue) => {
  if (editor) {
    editor.updateOptions({ readOnly: newValue })
  }
})

watch(() => props.theme, (newTheme) => {
  if (monacoInstance) {
    monacoInstance.editor.setTheme(newTheme)
  }
})

// 暴露方法给父组件
defineExpose({
  getEditor: () => editor,
  formatDocument: () => {
    if (editor) {
      editor.getAction('editor.action.formatDocument').run()
    }
  }
})
</script>

<style scoped>
.monaco-editor-container {
  width: 100%;
  height: 100%;
  min-height: 500px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  overflow: hidden;
}
</style>