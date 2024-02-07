export interface HttpResponse<T = any> {
    msg: string;
    code: number;
    data: T;
  }