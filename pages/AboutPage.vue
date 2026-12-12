<template>
<AppLayout :pageTitle="'about | cptx'" :description="'About cptx.ee: the manifesto, how to get in touch, and the legal docs.'" :canonicalURL="'https://cptx.ee/about/'" :lang="'en'" :ogType="'website'">
  <div class="list-container addons">
    <h1 class="addons-title">about</h1>
    <nav class="hub" aria-label="About">
      <a class="hub-row" href="/manifesto/"><span class="hub-name">manifesto</span><span class="hub-meta">why this site exists</span></a>
      <a class="hub-row" href="/contact/"><span class="hub-name">contact</span><span class="hub-meta">email and elsewhere</span></a>
      <a class="hub-row" href="/legaldocs/"><span class="hub-name">legal</span><span class="hub-meta">privacy · cookies · how it works</span></a>
      <a class="hub-row" href="/index.xml"><span class="hub-name">rss</span><span class="hub-meta">cptx.ee/index.xml</span></a>
      <a class="hub-row" href="https://github.com/cptx13/cptx.ee"><span class="hub-name">source</span><span class="hub-meta">github.com/cptx13/cptx.ee</span></a>
    </nav>
  </div>
</AppLayout>
</template>
