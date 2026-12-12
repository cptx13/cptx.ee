<template>
<AppLayout :pageTitle="title + ' | projects | cptx'" :description="'Projects: ' + title + '.'" :canonicalURL="'https://cptx.ee/projects/' + title + '/'" :lang="'en'" :ogType="'website'">
  <div class="list-container addons">
    <p class="addons-crumb"><a href="/projects/">projects</a> / {{ title }}</p>
    <h1 class="addons-title">{{ title }}</h1>
    <nav class="hub" :aria-label="title">
      <a v-for="p in projects" class="hub-row" :href="p.Href"><span class="hub-text"><span class="hub-name">{{ p.Title }}</span><span class="hub-sub">{{ p.Summary }}</span></span><span class="hub-meta">{{ p.Meta }}</span></a>
    </nav>
  </div>
</AppLayout>
</template>
