import { defineStore } from 'pinia'
import { ref } from 'vue'
import OSS from 'ali-oss'
import useDriverStore from '@/store/modules/driver'
import { FileItem } from '@arco-design/web-vue'
import { saveFile } from '@/api/file'
import { FileParam, FileInfo } from '@/types/file'

interface FileState {
    OSSClient?: OSS
    dir?: string
    fileList: FileItem[]
    percent: number
    uploading: boolean
}


const useFileStore = defineStore({
    id: 'file',
    state: (): FileState => ({
        OSSClient: undefined,
        dir: undefined,
        fileList: [] as FileItem[],
        percent: 0,
        uploading: false
    }),
    getters: {
        // getSts(): STSToken {
        //   return this.STSToken
        // }
        // fileList():FileItem[]{
        //     return this.fileList
        // }
    },
    actions: {
        async initOSSClient() {
            if (this.OSSClient == null) {
                const driverStore = useDriverStore()
                const stsToken = await driverStore.getSTSToken()
                this.$patch({
                    dir: stsToken.dir,
                    OSSClient: new OSS({
                        region: stsToken.region,
                        accessKeyId: stsToken.accessKeyId,
                        accessKeySecret: stsToken.accessKeySecret,
                        stsToken: stsToken.stsToken,
                        refreshSTSToken: async () => {
                            // 向您搭建的STS服务获取临时访问凭证。
                            const info = await driverStore.getSTSToken()
                            return {
                                accessKeyId: info.accessKeyId,
                                accessKeySecret: info.accessKeySecret,
                                stsToken: info.stsToken
                            }
                        },
                        // 刷新临时访问凭证的时间间隔，单位为毫秒。
                        refreshSTSTokenInterval: 300000,
                        // 填写Bucket名称。
                        bucket: stsToken.bucket
                    })
                })
            }
        },
        async saveFileInfo(item: FileItem, filePath: string) {
            let res = await saveFile({
                path: filePath,
                name: item.file?.name,
                size: item.file?.size,
                mime: item.file?.type,
            } as FileParam)
            const { key, name, size, url } = res.data
            this.$patch((state) => state.fileList.push({
                uid: key,
                name: name,
                url: url,
                file: item.file,
                status: 'done'
            } as FileItem))
        },
        async customUpload(item: FileItem) {
            try {
                if (this.OSSClient == null) {
                    await this.initOSSClient()
                }
                this.startUpload(0.3)
                const filePath = `${this.dir}/${item.name}`
                const r1 = await this.OSSClient?.put(filePath, item.file)
                this.startUpload(0.7)
                console.log('put success: %j', r1)
                await this.saveFileInfo(item, filePath)
                this.startUpload(1)
            } finally {
                this.startUpload(-1)
            }
        },
        startUpload(percent: number) {
            if (percent === -1) {
                this.$patch({
                    uploading: false,
                    percent: 0,
                })
            } else {
                this.$patch({
                    uploading: percent === 1 ? false : true,
                    percent: percent,
                })
            }
        }
    },
})
export default useFileStore