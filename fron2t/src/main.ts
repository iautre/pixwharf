import { createApp } from 'vue'
import ArcoVue from '@arco-design/web-vue'
import ArcoVueIcon from '@arco-design/web-vue/es/icon'
import '@arco-design/web-vue/dist/arco.css'
import '@/assets/style/global.less'
import App from './App.vue'
import {setupRouter} from '@/router/index'
import {setupStore} from '@/store/index'
import '@/api/interceptors'
const app = createApp(App)
app.use(ArcoVue, {});
app.use(ArcoVueIcon);
setupRouter(app)
setupStore(app)


app.mount('#app')

