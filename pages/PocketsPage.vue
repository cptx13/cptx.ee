<template>
<AppLayout :pageTitle="'pockets | cptx'" :description="'A collection of stuff I would love to carry in my pockets: books, links, articles, and other ways into the writing.'" :canonicalURL="'https://cptx.ee/pockets/'" :lang="'en'" :ogType="'website'">
  <div class="list-container addons">
    <h1 class="addons-title">pockets</h1>
    <nav class="hub" aria-label="Pockets">
      <a v-for="pocket in pockets" class="hub-row" :href="pocket.Href"><span class="hub-name">{{ pocket.Label }}</span><span class="hub-meta">{{ pocket.Meta }}</span></a>
      <a class="hub-row" href="/addons/today/"><span class="hub-name">on this day</span><span class="hub-meta">the same date, other years</span></a>
      <a class="hub-row" href="/addons/map/"><span class="hub-name">map</span><span class="hub-meta">every post, day by day</span></a>
      <a class="hub-row" href="/addons/words/"><span class="hub-name">words</span><span class="hub-meta">the words I use most</span></a>
      <a class="hub-row" href="/addons/places/"><span class="hub-name">city lights</span><span class="hub-meta">the places in the posts</span></a>
      <a class="hub-row" href="/addons/readers/"><span class="hub-name">readers</span><span class="hub-meta">people, not machines</span></a>
    </nav>
  </div>
</AppLayout>
</template>
