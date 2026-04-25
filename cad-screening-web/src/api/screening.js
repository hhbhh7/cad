import axios from 'axios'
import request from './request'

export function fetchScreenings(params) {
  return request.get('/screenings', { params })
}

export function fetchScreening(id) {
  return request.get(`/screenings/${id}`)
}

export function createScreening(data) {
  return request.post('/screenings', data)
}

export function saveClinical(id, data) {
  return request.put(`/screenings/${id}/clinical`, data)
}

export function submitScreening(id) {
  return request.post(`/screenings/${id}/submit`)
}

export function reviewScreening(id, data) {
  return request.post(`/screenings/${id}/review`, data)
}

export function uploadScreeningImage(id, formData) {
  return axios
    .post(`/api/v1/screenings/${id}/images`, formData, {
      headers: {
        Authorization: `Bearer ${localStorage.getItem('cad_token')}`,
        'Content-Type': 'multipart/form-data',
      },
    })
    .then((res) => {
      const body = res.data
      if (body.code !== 0) {
        return Promise.reject(new Error(body.message))
      }
      return body.data
    })
}

export function deleteScreeningImage(id, imgId) {
  return request.delete(`/screenings/${id}/images/${imgId}`)
}
