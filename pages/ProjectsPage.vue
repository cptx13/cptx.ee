<template>
<AppLayout :pageTitle="'projects | cptx'" :description="'Things I make and keep going: Café con C, every street in Tallinn, the builds and the sites.'" :canonicalURL="'https://cptx.ee/projects/'" :lang="'en'" :ogType="'website'">
  <div class="list-container addons">
    <h1 class="addons-title">projects</h1>
    <nav class="hub hub-big" aria-label="Projects">
      <a v-for="p in featured" class="hub-row" :href="p.Href"><span class="hub-text"><span class="hub-name">{{ p.Title }}</span><span class="hub-sub">{{ p.Summary }}</span></span><span class="hub-meta">{{ p.Meta }}</span></a>
    </nav>
    <nav class="hub" aria-label="Categories">
      <a v-for="c in categories" class="hub-row" :href="c.Href"><span class="hub-name">{{ c.Title }}</span><span class="hub-meta">{{ c.Meta }}</span></a>
    </nav>
  </div>
</AppLayout>
</template>
