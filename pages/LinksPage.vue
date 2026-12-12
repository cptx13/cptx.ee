<template>
<AppLayout :pageTitle="'links | cptx'" :description="'Links I like to have at hand, the articles I kept from them, and the latest from their feeds.'" :canonicalURL="'https://cptx.ee/pockets/links/'" :lang="'en'" :ogType="'website'">
  <div class="list-container addons">
    <p class="addons-crumb"><a href="/pockets/">pockets</a> / links</p>
    <h1 class="addons-title">links</h1>
    <p class="hm-filters lk-views"><a v-for="v in views" :href="v.Href" :class="{ 'hm-opt': true, 'hm-active': v.Active }" rel="nofollow">{{ v.Label }} <span class="writing-n">{{ v.N }}</span></a></p>

    <section v-if="showKept" class="lk-section">
      <h2 class="lk-head"><span>★ kept</span><span class="hub-meta">{{ keptCount }}</span></h2>
      <a v-for="k in kept" class="lk-row" :href="k.URL" rel="noopener"><span class="lk-date">{{ k.Date }}</span><span class="hub-text"><span class="lk-title">{{ k.Title }}</span><span class="hub-sub">{{ k.By }}</span></span></a>
      <p v-if="keptMore" class="home-all"><a href="/pockets/links/?view=kept">all {{ keptCount }} kept →</a></p>
    </section>

    <section v-if="showLatest" class="lk-section">
      <h2 class="lk-head"><span>latest</span><span class="hub-meta">from the feeds</span></h2>
      <a v-for="l in latest" class="lk-row" :href="l.URL" rel="noopener"><span class="lk-date">{{ l.Date }}</span><span class="hub-text"><span class="lk-title">{{ l.Title }}<span v-if="l.Kept" class="lk-star"> ★</span></span><span class="hub-sub">{{ l.Source }}</span></span></a>
      <p v-if="noLatest" class="hm-legend">The feed hasn't been fetched yet.</p>
    </section>

    <section v-for="s in sections" class="lk-section">
      <h2 class="lk-head"><span>{{ s.Title }}</span><span class="hub-meta">{{ s.Count }}</span></h2>
      <div class="lk-grid">
        <a v-for="l in s.Links" class="lk-link" :href="l.URL" rel="noopener"><span class="hub-text"><span class="lk-title">{{ l.Name }}</span><span class="hub-sub">{{ l.Host }}</span></span><span class="lk-marks"><span v-if="l.HasKept" class="lk-star">★ {{ l.Kept }}</span><span v-if="l.InFeed" class="lk-feed" title="in the feed">rss</span></span></a>
      </div>
    </section>
  </div>
</AppLayout>
</template>
