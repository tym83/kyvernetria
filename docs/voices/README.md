# Voices

This directory holds 24 short texts about women from different centuries and countries, and 18 statistical facts that show how common the experiences behind some of them are. Most texts retell, in our own words, something a woman wrote or said about her own life. The story of Ruby Payne-Scott, the later years of Kartini and some details elsewhere come from biographies and reference works. Every text links to the sources it came from.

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
| `sources` | `title`, `author`, `year`, `publisher`, `url` and `locator` (page, chapter or section) |
| `stats` | Identifiers of related facts in `stats.yaml` |

`stats.yaml` is a list of facts with `id`, `themes` (a fact can stand without a voice), `claim`, `value`, `unit`, `year` (the year the data describe), `country` and `source`. A `source` has `title` and `url`, and a `locator` with the page when it is a report. `year` is the publication year when the source does not give one for the data.

## How the texts were chosen

- A text rests on a primary source (a memoir, letter, diary, court or parliamentary record, lecture or interview) or on two independent reliable ones. An editor opened each source and found the passage before writing.
- Pages that could not be opened were not used, even when the story was well known. Viral quotations and composite characters are not accepted.
- Quotations match the source character by character, apart from line breaks. Texts under copyright are retold, with at most 25 words quoted.
- Where we found that sources disagree about a fact we rely on, the file names the versions. Eight of the 24 files carry such a note.
- Private life appears only as far as the woman herself, or a publication she took part in, made it public. The one exception is history that reached us through letters and biographies of women who have died.
- Violence is stated as a fact, without detail.
- Each voice speaks from her own values. A nun, a devoted wife, a single woman and a physicist are not corrected from one another's point of view.

## Diversity

No region has more than four voices. By region: Europe 4, North America 4, Latin America and the Caribbean 3, Africa 2, West Asia 2, South Asia 3, East Asia 2, Southeast Asia 1, Central Asia 1, Oceania 2. By tone: joy 6, hardship 2, ordinary 2, mixed 14. By kind: fragment 10, story 14.

"Not stated" in the faith column means that the retelling does not mention her faith.

| Region | Voice | Kind | Era | Faith in the text | Tone | Themes |
|---|---|---|---|---|---|---|
| Europe | [Claudia Severa](claudia-severa.yaml) | fragment | c. AD 97-105 | not stated | joy | friendship, ordinary_day |
| Europe | [Mary Somerville](mary-somerville.yaml) | story | 19th century | Christian | joy | old_age, education, work, faith |
| Europe | [Harriet Martineau](harriet-martineau.yaml) | fragment | 19th century | not stated | joy | life_without_children, work, love |
| Europe | [Marie Bashkirtseff](marie-bashkirtseff.yaml) | fragment | 19th century | not stated | hardship | ordinary_day |
| North America | [Martha Ballard](martha-ballard.yaml) | fragment | 18th century | not stated | ordinary | unpaid_work, ordinary_day, health, work |
| North America | [Lilly Ledbetter](lilly-ledbetter.yaml) | story | 20th-21st century | not stated | mixed | pay_gap, glass_ceiling, work |
| North America | [Zitkala-Sa](zitkala-sa.yaml) | fragment | 19th century | not stated | joy | education, motherhood, work |
| North America | [Sojourner Truth](sojourner-truth.yaml) | story | 19th century | Christian | mixed | motherhood, faith |
| Latin America and the Caribbean | [Sor Juana Inés de la Cruz](sor-juana.yaml) | story | 17th century | Catholic nun | mixed | education, faith, work |
| Latin America and the Caribbean | [Domitila Barrios de Chungara](domitila-barrios.yaml) | story | 20th century | not stated | hardship | unpaid_work, work, ordinary_day, motherhood |
| Latin America and the Caribbean | [Mary Seacole](mary-seacole.yaml) | story | 19th century | Christian | mixed | work, health, faith |
| Africa | [Wangari Maathai](wangari-maathai.yaml) | fragment | 20th century | not stated | mixed | ordinary_day, unpaid_work |
| Africa | [Leymah Gbowee](leymah-gbowee.yaml) | story | 21st century | interfaith movement | mixed | safety, friendship, faith, motherhood |
| West Asia | [Halide Edib Adıvar](halide-edib.yaml) | fragment | 19th century | Muslim | joy | faith, ordinary_day |
| West Asia | [Maryam Mirzakhani](maryam-mirzakhani.yaml) | fragment | 21st century | not stated | joy | work, education |
| South Asia | [Anandibai Joshee](anandibai-joshee.yaml) | story | 19th century | Hindu | mixed | health, education, motherhood, safety, faith |
| South Asia | [Bahinabai](bahinabai.yaml) | story | 17th century | Hindu (bhakti) | mixed | faith, love, friendship |
| South Asia | [Malala Yousafzai](malala-yousafzai.yaml) | story | 21st century | Muslim | mixed | education, safety, faith, friendship |
| East Asia | [Li Qingzhao](li-qingzhao.yaml) | story | 11th-12th century | not stated | mixed | love, education, ordinary_day |
| East Asia | [Yosano Akiko](yosano-akiko.yaml) | fragment | 20th century | not stated | mixed | motherhood, body, health |
| Southeast Asia | [Raden Adjeng Kartini](kartini.yaml) | story | 19th-20th century | Muslim family | mixed | education, love, motherhood, work |
| Central Asia | [Gulzhan Kokbayeva](gulzhan-kokbayeva.yaml) | fragment | 21st century | not stated | ordinary | work, glass_ceiling, ordinary_day |
| Oceania | [Queen Liliʻuokalani](liliuokalani.yaml) | story | 19th century | Christian | mixed | faith, work, ordinary_day, friendship |
| Oceania | [Ruby Payne-Scott](ruby-payne-scott.yaml) | story | 20th century | not stated | mixed | glass_ceiling, pay_gap, work, motherhood |

Sixteen of the 24 voices were recorded in English, and four more (Severa, Bashkirtseff, Bahinabai and Kartini) were read in English translation. New voices from Africa, Central Asia, Southeast Asia and the Pacific, in their original languages, would help most.

## Suggest a voice

1. Find a source that anyone can open, and note the page or section.
2. Copy an existing file, fill in every field, and use `null` where the source is silent.
3. Check the diversity table: a region that already has four voices needs a replacement rather than a fifth.
4. For a living woman, use only what she has published or agreed to publish.
5. Open the source again on another day, compare every date, name, number and quotation, and add a row to [VERIFICATION.md](VERIFICATION.md).

A voice that fails step 5 is removed, however good the story is.
