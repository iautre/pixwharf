import axios from 'axios'
import {LoginInfo, LoginParams, UserInfo} from '@/types/user'


export function getUserInfo() {
    // 通过传递泛型，以获得完整的类型提示。
    return axios.post<UserInfo>('/api/user/info')
}

export function login(data: LoginParams){
    // 通过传递泛型，以获得完整的类型提示。
    return axios.post<LoginInfo>('/api/login', data)
}