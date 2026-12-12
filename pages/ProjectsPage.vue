<template>
<AppLayout :pageTitle="'projects | cptx'" :description="'Things I make and keep going: Café con C, every street in Tallinn, and the builds behind this site.'" :canonicalURL="'https://cptx.ee/projects/'" :lang="'en'" :ogType="'website'">
  <div class="list-container addons">
    <h1 class="addons-title">projects</h1>
    <nav class="hub" aria-label="Projects">
      <a v-for="p in projects" class="hub-row" :href="p.Href"><span class="hub-name">{{ p.Title }}</span><span class="hub-meta">{{ p.Meta }}</span></a>
    </nav>
  </div>
</AppLayout>
</template>
