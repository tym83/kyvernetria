# Voices

This directory holds 51 short texts about women from different centuries and countries, and 18 statistical facts that show how common the experiences behind some of them are. Most texts retell, in our own words, something a woman wrote or said about her own life. The story of Ruby Payne-Scott, the later years of Kartini and some details elsewhere come from biographies and reference works. The inscription of Gotami Balasiri speaks of her in the third person, and Gyða's words are reported by whoever carved them. Every text links to the sources it came from.

A *story* has 60 to 150 words and follows one episode or one life. A *fragment* has 20 to 60 words and keeps a single impression: a birthday invitation, a night of prayer, a pair of heavy boots.

## Files

Each voice is one file, `<id>.yaml`:

| Field | Meaning |
|---|---|
| `id`, `kind`, `title`, `text` | Identifier (same as the file name), `story` or `fragment`, title and retelling |
| `person`, `born`, `died` | Name and years as strings, because some are approximate; `null` when unknown, when the source gives no date, or when the person is alive |
| `country`, `region`, `era`, `language` | Where and when she lived, and the language of the original text |
| `quote`, `quote_license` | Verbatim quotation in the language of the source we read, and the terms on which it is used |
| `quote_translation` | English translation; present only when `quote` is not in English |
| `themes`, `tone` | Theme keys from the table below; `joy`, `hardship`, `mixed` or `ordinary` |
| `worldview` | One line on what matters to her, written by the editors from the source; it is not a quotation |
| `disputed`, `dispute_note` | `true` when sources disagree on a fact in the file, with the versions we found and the one we follow |
| `sources` | `title`, `author`, `year`, `publisher`, `url` and `locator` (page, chapter or section). `primary: true` marks her own words, or a record made at the time, under the name of an editor or a translator; it is not needed when `author` names her |
| `stats` | Identifiers of related facts in `stats.yaml` |

`stats.yaml` is a list of facts with `id`, `themes` (a fact can stand without a voice), `claim`, `value`, `unit`, `year` (the year the data describe), `country` and `source`. A `source` has `title` and `url`, and a `locator` with the page when it is a report. `year` is the publication year when the source does not give one for the data.

## How the texts were chosen

- A text rests on a primary source (a memoir, letter, diary, court or parliamentary record, lecture or interview) or on two independent reliable ones. An editor opened each source and found the passage before writing.
- Pages that could not be opened were not used, even when the story was well known. Viral quotations and composite characters are not accepted.
- Quotations match the source character by character, apart from line breaks. Texts under copyright are retold, with at most 25 words quoted.
- Where we found that sources disagree about a fact we rely on, the file names the versions. Fourteen of the 51 files carry such a note.
- Private life appears only as far as the woman herself, or a publication she took part in, made it public. The one exception is history that reached us through letters, documents and biographies of women who have died.
- Violence is stated as a fact, without detail.
- Each voice speaks from her own values. A nun, a devoted wife, a single woman and a physicist are not corrected from one another's point of view.

## Diversity

South Asia has seven voices, and no other region has more than six. By region: Europe 6, North America 5, Latin America and the Caribbean 4, Africa 6, West Asia 5, South Asia 7, East Asia 4, Southeast Asia 5, Central Asia 5, Oceania 4. By tone: joy 11, hardship 6, ordinary 6, mixed 28. By kind: fragment 27, story 24.

"Not stated" in the faith column means that the retelling does not mention her faith.

| Region | Voice | Kind | Era | Faith in the text | Tone | Themes |
|---|---|---|---|---|---|---|
| Europe | [Claudia Severa](claudia-severa.yaml) | fragment | c. AD 97-105 | not stated | joy | friendship, ordinary_day |
| Europe | [Gyða](gyda.yaml) | fragment | Middle Ages | not stated | ordinary | ordinary_day |
| Europe | [Unknown woman of Novgorod](novgorod-letter-752.yaml) | fragment | late 11th or early 12th century | names God | hardship | love |
| Europe | [Mary Somerville](mary-somerville.yaml) | story | 19th century | Christian | joy | old_age, education, work, faith |
| Europe | [Harriet Martineau](harriet-martineau.yaml) | fragment | 19th century | not stated | joy | life_without_children, work, love |
| Europe | [Marie Bashkirtseff](marie-bashkirtseff.yaml) | fragment | 19th century | not stated | hardship | ordinary_day |
| North America | [Martha Ballard](martha-ballard.yaml) | fragment | 18th century | not stated | ordinary | unpaid_work, ordinary_day, health, work |
| North America | [Sojourner Truth](sojourner-truth.yaml) | story | 19th century | Christian | mixed | motherhood, faith |
| North America | [Zitkala-Sa](zitkala-sa.yaml) | fragment | 19th century | not stated | joy | education, motherhood, work |
| North America | [Edna Deacon](edna-deacon.yaml) | fragment | 20th century | not stated | joy | ordinary_day, unpaid_work |
| North America | [Lilly Ledbetter](lilly-ledbetter.yaml) | story | 20th-21st century | not stated | mixed | pay_gap, glass_ceiling, work |
| Latin America and the Caribbean | [Ana Juana](ana-juana.yaml) | story | 1580 | not stated | mixed | motherhood, ordinary_day |
| Latin America and the Caribbean | [Sor Juana Inés de la Cruz](sor-juana.yaml) | story | 17th century | Catholic nun | mixed | education, faith, work |
| Latin America and the Caribbean | [Mary Seacole](mary-seacole.yaml) | story | 19th century | Christian | mixed | work, health, faith |
| Latin America and the Caribbean | [Domitila Barrios de Chungara](domitila-barrios.yaml) | story | 20th century | not stated | hardship | unpaid_work, work, ordinary_day, motherhood |
| Africa | [Naunakhte](naunakhte.yaml) | fragment | c. 1150 BC | not stated | mixed | old_age, motherhood |
| Africa | [Umm Sitt al-Nās](umm-sitt-al-nas.yaml) | story | Middle Ages, undated in the source | not stated | hardship | safety, ordinary_day |
| Africa | [Emily Ruete (Sayyida Salme)](emily-ruete.yaml) | story | 19th century | the Koran as her guide | mixed | education |
| Africa | [Nosente](nosente.yaml) | fragment | 19th-20th century | not stated | mixed | work, ordinary_day |
| Africa | [Wangari Maathai](wangari-maathai.yaml) | fragment | 20th century | not stated | mixed | ordinary_day, unpaid_work |
| Africa | [Leymah Gbowee](leymah-gbowee.yaml) | story | 21st century | interfaith movement | mixed | safety, friendship, faith, motherhood |
| West Asia | [Lamassī](lamassi.yaml) | story | 19th century BC | not stated | mixed | work, unpaid_work, motherhood |
| West Asia | [Tarām-Kūbi](taram-kubi.yaml) | fragment | 19th century BC | not stated | mixed | love, work, ordinary_day |
| West Asia | [Šeru'a-eṭirat](sherua-eterat.yaml) | fragment | Neo-Assyrian period, reign of Esarhaddon | not stated | ordinary | education |
| West Asia | [Halide Edib Adıvar](halide-edib.yaml) | fragment | 19th century | Muslim | joy | faith, ordinary_day |
| West Asia | [Maryam Mirzakhani](maryam-mirzakhani.yaml) | fragment | 21st century | not stated | joy | work, education |
| South Asia | [Gotami Balasiri (Gautami Balashri)](gotami-balasiri.yaml) | fragment | 2nd century (c. 110 in the Indoskript database) | gift to a community of monks | ordinary | faith, motherhood |
| South Asia | [Gulbadan Begam](gulbadan-begam.yaml) | fragment | 16th century | not stated | joy | ordinary_day |
| South Asia | [Bahinabai](bahinabai.yaml) | story | 17th century | Hindu (bhakti) | mixed | faith, love, friendship |
| South Asia | [Rassundari Devi](rassundari-devi.yaml) | story | 19th century | Hindu | mixed | education, faith, unpaid_work |
| South Asia | [Anandibai Joshee](anandibai-joshee.yaml) | story | 19th century | Hindu | mixed | health, education, motherhood, safety, faith |
| South Asia | [Shantila Jimi](shantila-jimi.yaml) | story | 20th-21st century | not stated | mixed | ordinary_day, love |
| South Asia | [Malala Yousafzai](malala-yousafzai.yaml) | story | 21st century | Muslim | mixed | education, safety, faith, friendship |
| East Asia | [Women's association of Dunhuang](dunhuang-womens-association.yaml) | story | 959 | a nun heads the list | mixed | friendship, ordinary_day, faith |
| East Asia | [Li Qingzhao](li-qingzhao.yaml) | story | 11th-12th century | not stated | mixed | love, education, ordinary_day |
| East Asia | [Won's mother](wons-mother.yaml) | fragment | 1586 | not stated | mixed | love, motherhood |
| East Asia | [Yosano Akiko](yosano-akiko.yaml) | fragment | 20th century | not stated | mixed | motherhood, body, health |
| Southeast Asia | [Indradevī](indradevi.yaml) | fragment | late 12th or early 13th century | not stated | mixed | education, faith, work |
| Southeast Asia | [Sujātā (Mahākalyāṇavattī Śrīsujātā)](sujata.yaml) | fragment | 1577 | Buddhist | joy | faith, motherhood |
| Southeast Asia | [Bà Huyện Thanh Quan](ba-huyen-thanh-quan.yaml) | fragment | 19th century | not stated | mixed | ordinary_day |
| Southeast Asia | [Raden Adjeng Kartini](kartini.yaml) | story | 19th-20th century | Muslim family | mixed | education, love, motherhood, work |
| Southeast Asia | [Mi Mi Khaing](mi-mi-khaing.yaml) | fragment | 20th century | not stated | joy | ordinary_day |
| Central Asia | [Cukapae](cukapae.yaml) | fragment | c. 235-325 | not stated | ordinary | friendship, ordinary_day |
| Central Asia | [Miwnay](miwnay.yaml) | story | early 4th century, probably 313-314 | not stated | hardship | motherhood, safety |
| Central Asia | [Robia](robia.yaml) | fragment | 20th century | not stated | joy | ordinary_day |
| Central Asia | [Nurisa Kochkorova](nurisa-kochkorova.yaml) | fragment | 20th century | not stated | mixed | work, ordinary_day |
| Central Asia | [Gulzhan Kokbayeva](gulzhan-kokbayeva.yaml) | fragment | 21st century | not stated | ordinary | work, glass_ceiling, ordinary_day |
| Oceania | [Queen Liliʻuokalani](liliuokalani.yaml) | story | 19th century | Christian | mixed | faith, work, ordinary_day, friendship |
| Oceania | [Kalina Sarak](kalina-sarak.yaml) | story | 20th century | not stated | hardship | safety, ordinary_day |
| Oceania | [Ruby Payne-Scott](ruby-payne-scott.yaml) | story | 20th century | not stated | mixed | glass_ceiling, pay_gap, work, motherhood |
| Oceania | [Merimeri Penfold](merimeri-penfold.yaml) | story | 20th century | not stated | mixed | education |

Seventeen of the 51 voices were recorded in English. Another 19 were read in English translation. For 12 more the quotation is given in the original language: Chinese (two voices), Spanish (two), Bengali, Deg Xinag, Japanese, Māori, Mauwake, Old Norse, Old Novgorodian and Vietnamese. The sources for Nosente, Robia and Nurisa Kochkorova are in English and do not say which language the women spoke. New voices in their original languages would help most, above all from Latin America, East Asia and Oceania, which have four each.

## Suggest a voice

1. Find a source that anyone can open, and note the page or section.
2. Copy an existing file, fill in every field, and use `null` where the source is silent.
3. Check the diversity table: a region that already has six voices or more needs a replacement rather than an addition.
4. For a living woman, use only what she has published or agreed to publish.
5. Open the source again on another day, compare every date, name, number and quotation, and add a row to the verification log.

A voice that fails step 5 is removed, however good the story is.

## Verification logs

- [VERIFICATION.md](VERIFICATION.md) covers the first 24 voices and the statistical facts.
- [VERIFICATION-ancient.md](VERIFICATION-ancient.md) covers the 15 voices preserved on ancient and medieval objects.
- [VERIFICATION-regions.md](VERIFICATION-regions.md) covers the 12 voices added to widen the range of regions, and names the three that were rejected.
