export interface UserState {
    token: string | null,
    name: string,
    avatar: string,
    loginVisible: boolean,
  }

  export interface UserLoginInfo {
    username: string
    password: string
  }