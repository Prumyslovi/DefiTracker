import { useState, type FormEvent } from 'react'
import { api, setSession } from '../../api'
import type { User } from '../../types'

export function Login({onLogin}
