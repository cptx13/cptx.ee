<template>
<AppLayout :pageTitle="'newsletter | cptx'" :description="'The cptx.ee newsletter: a weekly issue (what changed, what was written, what is being written, other things worth passing on) and the occasional note about the site.'" :canonicalURL="'https://cptx.ee/newsletter/'" :lang="'en'" :ogType="'website'">
  <div class="list-container addons">
    <h1 class="addons-title">newsletter</h1>
    <div v-if="notice" class="nl-notice" role="status"><p class="nl-notice-title">{{ noticeTitle }}</p><p>{{ notice }}</p></div>
    <p class="hm-legend">Every Sunday, in English and Spanish. Every issue is also kept here.</p>

    <form v-if="signupOpen" class="nl-form" :action="signupAction" method="post">
      <label for="nl-email">your email</label>
      <div class="nl-row">
        <input id="nl-email" type="email" name="email" placeholder="you@example.com" required autocomplete="email">
        <button type="submit">subscribe</button>
      </div>
      <input type="hidden" name="embed" value="1">
      <p class="nl-note">Only your email address is kept; you confirm by email first, and every email has a one-click unsubscribe. <a class="nl-how" href="/legaldocs/privacy/#newsletter">How the newsletter works&nbsp;→</a></p>
    </form>
    <form v-if="!signupOpen" class="nl-form" action="#" method="post" onsubmit="return false">
      <label for="nl-email">your email</label>
      <div class="nl-row">
        <input id="nl-email" type="email" name="email" placeholder="you@example.com" disabled>
        <button type="submit" disabled>subscribe</button>
      </div>
      <p class="nl-note">Sign-up opens soon. Only your email address is kept; you confirm by email first, and every email has a one-click unsubscribe. <a class="nl-how" href="/legaldocs/privacy/#newsletter">How the newsletter works&nbsp;→</a></p>
    </form>

    <nav class="hub nl-issues" aria-label="Issues">
      <a v-for="issue in issues" class="hub-row" :href="issue.Path"><span class="hub-name">{{ issue.Title }}</span><span class="hub-meta">{{ issue.Label }} · {{ issue.Date }}</span></a>
      <a class="hub-row" href="/newsletter/kiosk/"><span class="hub-name">kiosk</span><span class="hub-meta">every issue as a cover</span></a>
    </nav>
  </div>
</AppLayout>
</template>
