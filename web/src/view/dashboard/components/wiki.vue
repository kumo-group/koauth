<template>
  <div class="grid grid-cols-2 gap-2">
    <a
      v-for="item in wikis"
      :key="item.url"
      :href="item.url"
      class="text-sm text-base-text no-underline hover:text-active"
      target="_blank"
    >
      {{ item.title }}
    </a>
  </div>
</template>

<script setup>
  const wikis = [
    {
      title: 'Vue3',
      url: 'https://v3.cn.vuejs.org/guide/introduction.html'
    },
    {
      title: 'GIN 文档',
      url: 'https://gin-gonic.com/'
    },
    {
      title: 'KMA 文档',
      url: 'https://github.com/kumo-group/koauth/'
    },
    {
      title: 'github 仓库',
      url: 'https://github.com/kumo-group/koauth/'
    }
  ]
</script>

<style scoped lang="scss"></style>
