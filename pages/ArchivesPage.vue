<template>
<AppLayout :pageTitle="'archives | cptx'" :description="'Things we keep: the books I wrote, the books, records and films Merzeede and I own, the photos, and the loops I run. CDs are next.'" :canonicalURL="'https://cptx.ee/archives/'" :lang="'en'" :ogType="'website'">
  <div class="list-container addons">
    <h1 class="addons-title">archives</h1>
    <nav class="hub" aria-label="Archives">
      <a v-if="hasMine" class="hub-row" href="/archives/written-by-me/"><span class="hub-name">written by me</span><span class="hub-meta">{{ mineCount }} books</span></a>
      <a class="hub-row" href="/archives/library/"><span class="hub-name">library</span><span class="hub-meta">{{ count }} books</span></a>
      <a v-if="hasVinyl" class="hub-row" href="/archives/vinyl/"><span class="hub-name">vinyl</span><span class="hub-meta">{{ vinylCount }} records</span></a>
      <a v-if="hasFilms" class="hub-row" href="/archives/films/"><span class="hub-name">films</span><span class="hub-meta">{{ filmsCount }} films</span></a>
      <a class="hub-row" href="/photos/"><span class="hub-name">photos</span><span class="hub-meta">places</span></a>
      <a v-if="hasRuns" class="hub-row" href="/archives/runs/"><span class="hub-name">runs</span><span class="hub-meta">{{ runsCount }} loops</span></a>
      <span class="hub-row hub-soon"><span class="hub-name">cds</span><span class="hub-meta">soon</span></span>
    </nav>
  </div>
</AppLayout>
</template>
