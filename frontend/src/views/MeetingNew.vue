<template>
  <div class="page-container">
    <div class="page-header">
      <h1 class="page-title">新建会议</h1>
    </div>

    <el-card shadow="never" style="max-width: 720px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <el-form-item label="会议标题" prop="title">
          <el-input v-model="form.title" placeholder="请输入会议标题" maxlength="200" show-word-limit />
        </el-form-item>
        <el-form-item label="会议描述">
          <el-input v-model="form.description" type="textarea" :rows="3" placeholder="可选" />
        </el-form-item>
        <el-form-item label="语言">
          <el-select v-model="form.language" style="width: 200px">
            <el-option label="中文" value="zh" />
            <el-option label="英文" value="en" />
            <el-option label="自动检测" value="" />
          </el-select>
        </el-form-item>
        <el-form-item label="音视频文件" prop="file">
          <el-upload
            ref="uploadRef"
            drag
            :auto-upload="false"
            :limit="1"
            accept="audio/*,video/*,.mp3,.wav,.m4a,.mp4,.mov,.avi,.mkv"
            :on-change="handleFileChange"
            :on-remove="handleFileRemove"
          >
            <el-icon class="el-icon--upload" :size="48"><UploadFilled /></el-icon>
            <div class="el-upload__text">将文件拖到此处，或<em>点击上传</em></div>
            <template #tip>
              <div class="el-upload__tip">支持 mp3/wav/m4a/mp4/mov 等常见音视频格式</div>
            </template>
          </el-upload>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="submitting" @click="handleSubmit">开始处理</el-button>
          <el-button @click="$router.back()">取消</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { meetingApi } from '@/api'

const router = useRouter()
const formRef = ref()
const uploadRef = ref()
const submitting = ref(false)
const selectedFile = ref(null)

const form = reactive({
  title: '',
  description: '',
  language: 'zh',
  file: null
})

const rules = {
  title: [{ required: true, message: '请输入会议标题', trigger: 'blur' }],
  file: [{
    required: true,
    validator: (_rule, value, callback) => {
      if (!value) callback(new Error('请上传音视频文件'))
      else callback()
    },
    trigger: 'change'
  }]
}

function handleFileChange(file) {
  selectedFile.value = file.raw ?? null
  form.file = selectedFile.value
  formRef.value?.clearValidate('file')
}

function handleFileRemove() {
  selectedFile.value = null
  form.file = null
}

async function handleSubmit() {
  await formRef.value.validate()
  submitting.value = true

  try {
    const formData = new FormData()
    formData.append('title', form.title)
    formData.append('description', form.description)
    formData.append('language', form.language)
    formData.append('file', selectedFile.value)

    const { data } = await meetingApi.create(formData)
    ElMessage.success('上传成功，正在处理中')
    router.push(`/meetings/${data.id}`)
  } catch (e) {
    ElMessage.error(e.message)
  } finally {
    submitting.value = false
  }
}
</script>
