<template>
    <!-- <a-modal v-model:visible="userStore.loginVisible" @ok="handleSubmit" @cancel="userStore.loginCancel">
        <template #title>
            登陆
        </template> -->
        <a-form :model="form" :style="{ width: '100%' }">
            <a-form-item field="account" label="账号">
            <a-input
                v-model="form.account"
                placeholder="账号"
            />
            </a-form-item>
            <a-form-item field="code" label="密码">
                <a-input-password v-model="form.code" placeholder="密码" />
            </a-form-item>
            <a-form-item>
                <a-button @click="handleSubmit">登陆</a-button>
            </a-form-item>
        </a-form>
    <!-- </a-modal> -->
</template>
<script lang="ts" setup>
import {reactive} from 'vue'
import useUserStore from '@/store/modules/user'
import { LoginParams } from '@/types/user'
import { Message } from '@arco-design/web-vue'
import { useRouter } from 'vue-router';
const router = useRouter()
const userStore = useUserStore()
const form = reactive({
    account: '',
    code: ''
})
const handleSubmit = async function(){
    await userStore.login(form as LoginParams)
    Message.success("登陆成功")
    router.push({ name: 'home' })
}

</script>