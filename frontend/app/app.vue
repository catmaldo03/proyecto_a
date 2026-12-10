<script setup lang="ts">
useHead({
  meta: [
    { name: 'viewport', content: 'width=device-width, initial-scale=1' }
  ],
  link: [
    { rel: 'icon', href: '/favicon.ico' }
  ],
  htmlAttrs: {
    lang: 'en'
  }
})

const title = 'Nuxt Starter Template'
const description = 'A clean slate for your next Nuxt app. Everything you need to start, nothing you\'ll delete. Nuxt UI, Tailwind CSS, TypeScript and ESLint, configured and ready to go.'

useSeoMeta({
  title,
  description,
  ogTitle: title,
  ogDescription: description,
  ogImage: 'https://ui.nuxt.com/assets/templates/nuxt/starter-light.png',
  twitterCard: 'summary_large_image'
})


</script>

<template>
  <UApp>
    <div class="flex flex-col min-h-screen">
      <UHeader :ui="{ root: 'border-transparent' }">
        <template #left>
          <NuxtLink
            to="/"
            class="focus-visible:outline-3 outline-primary/25 rounded-md p-1 -ms-1"
          >
            <AppLogo class="w-auto h-6 shrink-0" />
          </NuxtLink>

          <TemplateMenu />
        </template>

        <template #right>
          <UButton to="/users/create_user">Crear usuario</UButton>

          <USeparator
            orientation="vertical"
            class="hidden lg:block h-5 mx-2"
          />

          <UColorModeButton />
        </template>
      </UHeader>

      <UMain class="flex-1 flex items-center min-h-0">
        <NuxtPage />
      </UMain>

      
    </div>
  </UApp>
</template>
