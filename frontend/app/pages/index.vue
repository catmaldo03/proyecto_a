<script setup lang="ts">
import { h, resolveComponent } from 'vue'
import type { TableColumn } from '@nuxt/ui'
const UBadge = resolveComponent('UBadge')
const UButton = resolveComponent('UButton')
type Usuario = {
  id: string
  rol: 'Visitante' | 'Administrador'
  usuario: string
}

const data = ref<Usuario[]>([
  {
    id: '4600',
    rol: 'Visitante',
    usuario: 'userVisit',
  },
  {
    id: '4599',
    rol: 'Administrador',
    usuario: 'userAdmin',
  },
])
const columns: TableColumn<Usuario>[] = [
  {
    accessorKey: 'id',
    header: '#',
    cell: ({ row }) => `#${row.getValue('id')}`
  },
  {
    accessorKey: 'rol',
    header: 'Rol',
    cell: ({ row }) => {
      const color = {
        Visitante: 'success' as const,
        Administrador: 'error' as const,
      }[row.getValue('rol') as string]

      return h(UBadge, { class: 'capitalize', variant: 'subtle', color }, () =>
        row.getValue('rol')
      )
    }
  },
  {
    accessorKey: 'usuario',
    header: 'Usuario',
  },
  { //ver si es mas conveniente hacer esto o si separa las columnas
    header: 'Acciones',
    id: 'acciones',
    cell: ({ row }) =>
      [h(UButton, {
        label: 'Editar usuario',
        color:'warning',
        onClick: () => {
        }
      }),h(UButton, {
        label: 'Eliminar usuario',
        color:'error',
        onClick: () => {
        }
      })]
      
  }
]
</script>
<template>
  Pagina de inicio
  <UTable  :data="data" :columns="columns" class="flex-1"/>
</template>
