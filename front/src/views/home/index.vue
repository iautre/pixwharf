<template>
    <a-spin :loading="uploading">
        <a-upload draggable :show-link="false" :show-file-list="false" @progress="onProgress"
            :custom-request="customRequest" :on-before-upload="onBeforeUpload" action="">
            <template #upload-button>
                <div style="
                    color: var(--color-text-1);
                    border: 1px dashed var(--color-fill-4);
                    height: 320px;
                    width: calc(100vw - 60px);
                    min-width: 810px;
                    margin: 0 auto;
                    border-radius: 2;
                    line-height: 320px;
                    text-align: center;">
                    <div v-show="uploading === false">
                        点击或者图片拖动到这里上传
                    </div>
                </div>
            </template>
        </a-upload>
        <template #element>
            <a-progress type="circle" size="large" animation :percent="percent" />
        </template>
    </a-spin>
    <div style="width:100%;max-width:900px; margin:0 auto;">
        <a-space direction="vertical" fill>
            <template v-for="fileItem in fileList" :key="fileItem.uuid">
                <PhotoCard :file-info="fileItem" style="width:100%;" />
            </template>
        </a-space>
    </div>
</template>
  
<script lang="ts" setup>
import { storeToRefs } from 'pinia'
import PhotoCard from '@/components/PhotoCard.vue'
import useFileStore from '@/store/modules/file'
import { defineComponent, ref, computed } from 'vue'
import { Message, RequestOption, UploadRequest } from '@arco-design/web-vue'

const file = ref()
const filePercent = ref()
const fileStore = useFileStore()
const { fileList, percent, uploading } = storeToRefs(fileStore)
debugger
const onProgress = (currentFile: any) => {
    console.log(currentFile)
    file.value = currentFile
    filePercent.value = currentFile.percent
}

const onBeforeUpload = async (e: any) => {
    try {
        fileStore.startUpload(0)
        await fileStore.initOSSClient()
        fileStore.startUpload(0.1)
        return true
    }catch(err){
        return false
    } finally {
        fileStore.startUpload(-1)
    }
}
const customRequest = (option: RequestOption): UploadRequest => {
    const { fileItem } = option
    fileStore.customUpload(fileItem).then(res => {
        Message.success("上传成功")
        // console.log(fileList)
    }).catch(err => {
        Message.error(err)
    })
    return {
        abort() {
        }
    }
}
</script>
<style scoped>
.home-upload {}

.home-upload .upload-button {
    margin: 0 auto;
    top: 0px;
    text-align: center;
}

.home-upload .upload-button-text {
    /* margin: 0 auto;
    text-align: center; */
}
</style>