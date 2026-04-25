import request from './request'

/** 登录页拉取医院列表（无需 token） */
export function fetchLoginHospitals() {
  return request.get('/auth/hospitals')
}

export function login(data) {
  return request.post('/auth/login', data)
}
