<template>
<AppLayout :pageTitle="pageTitle" :description="description" :canonicalURL="canonical" :lang="'en'" :ogType="'article'">
  <div class="list-container addons runs">
    <p class="addons-crumb"><a href="/archives/">archives</a> / <a href="/archives/runs/">runs</a> / {{ title }}</p>
    <h1 class="addons-title">{{ title }}</h1>
    <p class="hm-stats">{{ km }} km · loop · {{ place }}</p>
    <p v-if="hasNote" class="rn-disclaimer">{{ note }}</p>
    <figure class="rn-map" v-html="map"></figure>
    <p v-if="hasMissed" class="rn-credit"><span class="rn-key-missed" aria-hidden="true"></span> dashed: a guess at what the recording missed, not counted in the distance</p>
    <p class="rn-credit">map data © <a href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a> · <a href="/archives/runs/">how these maps are made</a></p>

    <div v-if="hasStops">
      <h2 class="addons-sub">along the way</h2>
      <ol class="rn-stops">
        <li v-for="s in stops"><span class="rn-num" aria-hidden="true">{{ s.N }}</span><span class="rn-stop"><strong>{{ s.Name }}</strong><span v-if="s.HasNote" class="rn-note">{{ s.Note }}</span><a v-if="s.HasWiki" class="rn-wiki" :href="s.Wiki" rel="noopener">{{ s.WikiLabel }} ↗</a></span></li>
      </ol>
    </div>

    <p class="hm-stats rn-nav"><a v-if="hasPrev" :href="prev.Href">← {{ prev.Title }}</a><a v-if="hasNext" :href="next.Href">{{ next.Title }} →</a></p>
    <p class="hm-stats wb-back"><a href="/archives/runs/">← all runs</a></p>
  </div>
</AppLayout>
</template>
