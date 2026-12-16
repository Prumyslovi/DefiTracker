import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Plus, X } from 'lucide-react'
import { api } from '../../api'
import { PRIORITY_LABELS, STATUSES, STATUS_LABELS, type Priority, type Task, type TaskStatus, type User } from '../../types'
import { PageHeading } from '../../shared/ui/PageHeading'

const priorityClass:Record<Priority,string>={low:'priority-low',normal:'priority-normal',high:'priority-high',critical:'priority-critical'}

export function TasksPage(p:{tasks:Task[];loading:boolean;error:unknown;onOpen:(t:Task)=>void;onCreate:()=>void;search:string;setSearch:(s:string)=>void;status:string;setStatus:(s:string)=>void;priority:string;setPriority:(s:string)=>void}

export function TaskCard({task,onClick}

export function TaskDialog({task,user,onClose,onChanged}

export function CreateTask({onClose,onCreated}
