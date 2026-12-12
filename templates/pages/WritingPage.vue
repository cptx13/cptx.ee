<template>
<AppLayout :pageTitle="'writing'" :description="'every croquis, rima and recuerdo'" :canonicalURL="'https://cptx.ee/writing/'" :lang="'en'" :ogType="'website'">
  <h1 class="addons-title">writing</h1>
  <p class="writing-sections"><a href="/categories/croquis/">croquis</a> <span class="writing-n">{{ croquisCount }}</span> · <a href="/rimas/">rimas</a> <span class="writing-n">{{ rimasCount }}</span> · <a href="/categories/recuerdos/">recuerdos</a> <span class="writing-n">{{ recuerdosCount }}</span></p>
  <div class="list-container">
    <div class="list-toolbar">
      <span class="list-toolbar-title">posts ({{ postCount }})</span>
    </div>
    <form class="home-search" action="/search/" method="get" role="search">
      <svg class="home-search-icon" aria-hidden="true" fill="currentColor" viewBox="0 0 24 24" width="16" height="16"><path d="M15.5 14h-.79l-.28-.27A6.47 6.47 0 0 0 16 9.5 6.5 6.5 0 1 0 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z"/></svg>
      <input id="post-search" type="search" name="q" placeholder="search posts…" aria-label="Search posts" autocomplete="off" enterkeyhint="search">
      <kbd class="home-search-key" aria-hidden="true">/</kbd>
    </form>
    <p id="search-full" class="home-search-full" hidden><a id="search-full-link" href="/search/">↵ search the full text of every post and the library</a></p>
    <div id="post-list">
      <PostEntry v-for="post in posts" :dateFormatted="post.DateShort" :path="post.Path" :title="post.Title"></PostEntry>
    </div>
    <p id="no-results" class="home-no-results" hidden>No titles match — press enter to search the full text.</p>
  </div>
</AppLayout>
</template>
