<template>
<AppLayout :pageTitle="'links | cptx'" :description="'Links I like to have at hand, the articles I kept from them, and the latest from their feeds.'" :canonicalURL="'https://cptx.ee/pockets/links/'" :lang="'en'" :ogType="'website'">
  <div class="list-container addons">
    <p class="addons-crumb"><a href="/pockets/">pockets</a> / links</p>
    <h1 class="addons-title">links</h1>
    <p class="hm-filters lk-views"><a v-for="v in views" :href="v.Href" :class="{ 'hm-opt': true, 'hm-active': v.Active }" rel="nofollow">{{ v.Label }} <span class="writing-n">{{ v.N }}</span></a></p>

    <section v-if="showKept" class="lk-block">
      <h2 class="lk-head"><span class="lk-ico lk-k">★</span> kept <span class="writing-n">{{ keptCount }}</span></h2>
      <a v-for="k in kept" class="lk-line" :href="k.URL" rel="noopener"><span class="lk-date">{{ k.Date }}</span><span class="lk-t">{{ k.Title }}</span><span class="lk-by">{{ k.By }}</span></a>
      <a v-if="keptMore" class="lk-more" href="/pockets/links/?view=kept">all {{ keptCount }} →</a>
    </section>

    <section v-if="showLatest" class="lk-block">
      <h2 class="lk-head"><span class="lk-ico lk-f">◉</span> feed <span class="writing-n">{{ feedCount }} blogs</span></h2>
      <a v-for="l in latest" class="lk-line" :href="l.URL" rel="noopener"><span class="lk-date">{{ l.Date }}</span><span class="lk-t">{{ l.Title }}<span v-if="l.Kept" class="lk-k"> ★</span></span><span class="lk-by">{{ l.Source }}</span></a>
      <p v-if="noLatest" class="hm-legend">The feed hasn't been fetched yet.</p>
      <a v-if="latestMore" class="lk-more" href="/pockets/links/?view=latest">all latest →</a>
    </section>

    <section v-if="showLinks" class="lk-block">
      <h2 class="lk-head"><span class="lk-ico">↗</span> links <span class="writing-n">{{ linkCount }}</span></h2>
      <p class="lk-index"><a v-for="s in sections" :href="s.Anchor">{{ s.Slug }} <span class="writing-n">{{ s.Count }}</span></a></p>
      <div v-for="s in sections" class="lk-sec" :id="s.Slug">
        <h3 class="lk-sec-t">{{ s.Title }}</h3>
        <ul class="lk-cols">
          <li v-for="l in s.Links"><a :href="l.URL" rel="noopener" :title="l.Host">{{ l.Name }}</a><span v-if="l.HasKept" class="lk-k" title="articles kept"> ★{{ l.Kept }}</span><span v-if="l.InFeed" class="lk-f" title="in the feed"> ◉</span></li>
        </ul>
      </div>
      <p class="hm-legend">★ articles I kept from it · ◉ in the feed</p>
    </section>
  </div>
</AppLayout>
</template>
