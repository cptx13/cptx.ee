<template>
<AppLayout :pageTitle="'projects | cptx'" :description="'Things I make and keep going: Café con C, every street in Tallinn, the builds and the sites.'" :canonicalURL="'https://cptx.ee/projects/'" :lang="'en'" :ogType="'website'">
  <div class="list-container addons">
    <h1 class="addons-title">projects</h1>
    <div class="pj-featured">
      <a v-for="p in featured" class="pj-card" :href="p.Href">
        <span class="pj-top"><span :class="'pj-status pj-' + p.Status">{{ p.StatusLabel }}</span><span class="hub-meta">{{ p.Meta }}</span></span>
        <span class="pj-title">{{ p.Title }}</span>
        <span class="pj-sum">{{ p.Summary }}</span>
      </a>
    </div>
    <section v-for="c in categories" class="pj-cat">
      <h2 class="lk-head"><a :href="c.Href">{{ c.Title }}</a> <span class="writing-n">{{ c.Meta }}</span></h2>
      <a v-for="p in c.Projects" class="pj-row" :href="p.Href"><span class="pj-name">{{ p.Title }}</span><span class="pj-sum">{{ p.Summary }}</span><span :class="'pj-status pj-' + p.Status">{{ p.StatusLabel }}</span></a>
    </section>
  </div>
</AppLayout>
</template>
