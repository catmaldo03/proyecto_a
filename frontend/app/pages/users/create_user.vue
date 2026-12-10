<script setup lang="ts">
import * as v from 'valibot'
import type { FormSubmitEvent } from '@nuxt/ui'

const items = ['Visitante', 'Administrador de recursos', 'Administrador de sistema'] as const

type Rol = typeof items[number]

const state = reactive({
  username: '',
  password: '',
  rol: 'Visitante' as Rol
})

const schema = v.object({
  username: v.pipe(v.string(), v.minLength(1, 'El usuario es requerido')),
  password: v.pipe(v.string(), v.minLength(8, 'Debe tener al menos 8 caracteres')),
  rol: v.picklist(items, 'Selecciona un rol válido')
})

type Schema = v.InferOutput<typeof schema>

const toast = useToast()

async function onSubmit(event: FormSubmitEvent<Schema>) {
  toast.add({ title: 'Success', description: 'The form has been submitted.', color: 'success' })
  console.log(event.data)
}
</script>

<template>
  <UForm :schema="schema" :state="state" class="space-y-4" @submit="onSubmit">
    <UFormField label="Username" name="username">
      <UInput v-model="state.username" />
    </UFormField>

    <UFormField label="Password" name="password">
      <UInput v-model="state.password" type="password" />
    </UFormField>
    

     <UFormField label="Rol" name="rol">
      <UInputMenu v-model="state.rol" :items="[...items]" />
    </UFormField>

    <UButton type="submit">
      Submit
    </UButton>
  </UForm>
</template>
