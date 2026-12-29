# Verification log

On 2026-12-29, after the texts had been written, every source was downloaded again and compared with the files. The strings in the second column were searched for in the new copy; each one supports a date, name, number or event in the text. Quotations were compared character by character, ignoring line breaks, the shape of apostrophes and the spaces that scanning adds.

How particular sources were read:

- For Project Gutenberg books the plain-text file of the same edition was read, and for Internet Archive books the text layer of the scan.
- Library of Congress headings were confirmed through the catalogue's label service, which returns the heading in its response. The record page itself refuses automated clients.
- World Bank figures come from its public API, because the pages for readers refuse automated clients.

The check led to these corrections:

| id | Correction |
|---|---|
| lilly-ledbetter | The title of the Senate hearing was wrong; it is "Barriers to Justice: Examining Equal Pay for Equal Work" |
| li-qingzhao | Life dates changed to 1084 and c. 1155, with the Library of Congress dates given in the dispute note |
| ruby-payne-scott | The year she returned to work differs between sources (1961 and 1963), so the text says "in the 1960s" |
| mary-somerville | Edition year corrected to 1874, and the chapter numbers corrected |
| claudia-severa | "Wife of an officer" and "northern frontier" removed, because the cited page does not say so |
| kartini | She asks whether she has the right to break her parents' hearts; the draft said that she could not |
| leymah-gbowee | "Sat" changed to "stood", as in the lecture |

## Independent check

On the same day a second reader, who had not written the texts, compared every file with its sources. All quotations matched, and so did the values of the statistics. The reader found errors in the retellings, the editorial lines and the use of the statistics, which the log had marked as confirmed.

Corrected in the retellings:

| id | Correction |
|---|---|
| kartini | She wanted never "to be obliged to marry", not never to marry. Her translator and a later biography disagree about her marriage, and the file now gives both accounts |
| sor-juana | The teacher did not believe the child. Her reasons for entering the convent now include her reservations about it |
| li-qingzhao | The tea game belongs to the later years in Qingzhou, and the journey south in 1127 began with a family funeral |
| leymah-gbowee | The prize was shared. Her lecture and NobelPrize.org give different years for the start of the movement |
| sojourner-truth | The boy denied his mother before the judge, before he was returned to her |
| domitila-barrios | The early start applied especially, not only, when her husband was on the first shift |
| gulzhan-kokbayeva | Her colleagues doubted her answers because they thought her too young and inexperienced |
| ruby-payne-scott | "Discovered three of the five categories" replaced by the wording of the Australian Dictionary of Biography, "played a central role" |
| lilly-ledbetter | The note gave her the first hard evidence; it was not the first she had heard of the matter |
| harriet-martineau | The illness of her suitor is described as in the source |
| mary-seacole | Her partner, Mr Day, is mentioned |
| mary-somerville, martha-ballard | "Friend" and "neighbour" removed, because the sources do not use these words |
| liliuokalani | "Last monarch" now has a source, the U.S. National Archives |
| halide-edib | The disagreement about her year of birth is noted, and the edition is dated 1926 |

The `worldview` line was rewritten in 10 files, where it had said more than the woman did. Marie Bashkirtseff's file lost the themes `safety` and `body`, because her entry is about convention and mentions neither.

Corrected in the statistics:

- Five facts cited press releases or a fact sheet. They now cite the reports, with page numbers.
- `water-collection-world` had said "women and girls aged 15 and over". The report counts women (63 per cent) and girls (7 per cent), so the age limit was removed.
- `unpaid-care-hours-world`, `earnings-ratio-us-2024`, `pay-gap-eu-2024`, `violence-lifetime-world` and `women-avoid-places-eu` now state whom and what they cover.
- `women-in-parliaments-world` now cites IPU Parline. It was unlinked from Gulzhan Kokbayeva and Ruby Payne-Scott, whose stories have nothing to do with parliaments, and is not linked to any voice.
- `earnings-ratio-us-2024` was unlinked from Ruby Payne-Scott, who worked in Australia in the 1940s.
- `women-avoid-places-eu` was unlinked from Marie Bashkirtseff, who does not write about fear of attack. It is not tied to a voice and is found by its theme, `safety`.
- The licence of the Vindolanda translation is stated with the reservation that the site names CC BY 4.0 for its texts in general.
- `female-basic-wage-australia-1950` was added and linked to Ruby Payne-Scott, and `women-in-management-us-2025` was added and linked to Lilly Ledbetter.

Not verified:

- The imprint of the scan of Halide Edib's *Memoirs* reads 1923, but the text mentions 1925. The Open Library catalogue gives 1926. The Library of Congress, HathiTrust and WorldCat catalogues could not be consulted.
- The books behind two web sources were not read: the biographies of Ruby Payne-Scott by W. M. Goss and of Sojourner Truth by Nell Irvin Painter.
- The 1950 judgment that set the female basic wage in Australia could not be opened. The fact cites the official Labour Report, read in the copy kept by the Internet Archive because the site of the Australian Bureau of Statistics was unavailable on that day.

## Sources and passages

| id | What was checked | Address | Date | Result |
|---|---|---|---|---|
| claudia-severa | quotation, character by character; `11 September`; `to make the day more enjoyable`; `My Aelius and my little son send`; `a.d. 97-105`; `Lepidinae`; `m2` | <https://romaninscriptionsofbritain.org/inscriptions/TabVindol291> | 2026-12-29 | confirmed |
| mary-somerville | quotation, character by character; `Miss Ogilvie`; `strange looking lines mixed with letters`; `going to a bookseller and asking for Euclid the thing was impossible`; `he soon brought me "Euclid"`; `I wrapped myself in a blanket`; `I am now in my 92nd year`; `extremely deaf`; `I attack them again on the morrow`; `solemn voyage`; `my daughters support my tottering steps`; `1874`; `MURRAY` | <https://www.gutenberg.org/ebooks/27747> | 2026-12-29 | confirmed |
| mary-somerville | `26 December 1780`; `29 November 1872` | <https://mathshistory.st-andrews.ac.uk/Biographies/Somerville/> | 2026-12-29 | confirmed |
| harriet-martineau | quotation, character by character; `He became suddenly insane`; `very thankful for not having married`; `My strong will, combined with anxiety of conscience`; `speak out with absolute freedom`; `a quarter of a century`; `JAMES R. OSGOOD AND COMPANY`; `1877`; quotation read on the scan of p. 102, because the OCR text has "ptobably" | <https://archive.org/details/harrietmartineau01mart> | 2026-12-29 | confirmed |
| harriet-martineau | `1802-1876` | <https://id.loc.gov/authorities/names/label/Martineau%2C%20Harriet%2C%201802-1876> | 2026-12-29 | confirmed |
| marie-bashkirtseff | quotation, character by character; `Thursday, January 2`; `artistically arranged shop windows`; `visit the churches and the museums`; `the old streets of the city in the evening`; `CASSELL`; `1889` | <https://archive.org/details/mariebashkirtsef00bash> | 2026-12-29 | confirmed |
| marie-bashkirtseff | `1858`; `1884`; `1860` | <https://www.encyclopediaofukraine.com/display.asp?linkpath=pages%5CB%5CA%5CBashkirtsevaMariia.htm> | 2026-12-29 | confirmed |
| marie-bashkirtseff | `1860-1884` | <https://id.loc.gov/authorities/names/label/Bashkirtseff%2C%20Marie%2C%201860-1884> | 2026-12-29 | confirmed |
| martha-ballard | quotation, character by character; `Nursing my Cow`; `amazeingly Sweld`; `at 11h Evn`; `near ye middle of the night`; `Densmore Calls me to his house`; `Sett up till Day` | <https://dohistory.org/diary/1795/11/17951123_txt.html> | 2026-12-29 | confirmed |
| martha-ballard | `1735`; `1812` | <https://dohistory.org/martha/> | 2026-12-29 | confirmed |
| lilly-ledbetter | quotation, character by character; `Barriers to Justice`; `110-802`; `almost 20 years`; `handful of women supervisors`; `anonymous note in my mailbox`; `15 percent and 40 percent`; `the jury`; `I will never receive the pay I deserve` | <https://www.govinfo.gov/content/pkg/CHRG-110shrg48537/html/CHRG-110shrg48537.htm> | 2026-12-29 | confirmed |
| lilly-ledbetter | `05-1074`; `2007`; `Alito, J., delivered the opinion of the Court`; `Ginsburg, J., filed a dissenting opinion` | <https://www.law.cornell.edu/supct/html/05-1074.ZS.html> | 2026-12-29 | confirmed |
| lilly-ledbetter | `Jan. 29, 2009`; `Chandelis Duster`; `dies at 86` | <https://www.npr.org/2024/10/14/nx-s1-5152538/lilly-ledbetter-pay-equity-obituary> | 2026-12-29 | confirmed |
| lilly-ledbetter | `1938-2024` | <http://encyclopediaofalabama.org/article/lilly-ledbetter/> | 2026-12-29 | confirmed |
| zitkala-sa | quotation, character by character; `bunches of colored beads`; `an awl`; `original designs`; `I had to finish whatever I began`; `outline of yellow upon a background of dark blue`; `red and myrtle-green`; `1921` | <https://www.gutenberg.org/ebooks/10376> | 2026-12-29 | confirmed |
| zitkala-sa | `1876`; `1938`; `Yankton` | <https://www.nps.gov/people/zitkala-sa.htm> | 2026-12-29 | confirmed |
| sojourner-truth | quotation, character by character; `the boy cried aloud`; `persisted in denying his mother`; `Ulster County`; `a boy of five years`; `his own home in Alabama`; `prohibited the sale of any slave out of the State`; `on foot and alone`; `I have no money, but God has enough`; `gave her lodgings for the night`; `the Grand Jury`; `What! wait another court`; `delivered into the hands of the mother` | <https://www.gutenberg.org/ebooks/1674> | 2026-12-29 | confirmed |
| sojourner-truth | `1797`; `1883` | <https://www.nps.gov/articles/sojourner-truth.htm> | 2026-12-29 | confirmed |
| sojourner-truth | `Arlene Balkansky`; `Anti-Slavery Bugle`; `Marius Robinson`; `as early as 1875`; `1863`; `There is no evidence, though, that Truth`; `president` | <https://blogs.loc.gov/headlinesandheroes/2021/04/sojourner-truths-most-famous-speech/> | 2026-12-29 | confirmed |
| sor-juana | quotation, character by character; `no había cumplido los tres años`; `comer queso`; `me lo había de volver a cortar`; `total negación que tenía al matrimonio`; `salvación`; `se despedaza en el almíbar`; `trompillo` | <https://www.ensayistas.org/antologia/XVII/sorjuana/sorjuana1.htm> | 2026-12-29 | confirmed |
| sor-juana | `total negación que tenía al matrimonio` | <https://es.wikisource.org/wiki/Respuesta_a_sor_Filotea_de_la_Cruz> | 2026-12-29 | confirmed |
| sor-juana | `1651-1695`; `baptized on December 2, 1648` | <https://acmrs.asu.edu/sites/default/files/2022-07/v14_1_Laberinto_Volek.pdf> | 2026-12-29 | confirmed |
| domitila-barrios | quotation, character by character; `cien salteñas`; `pelan papas, zanahorias`; `de las 8 hasta la 1`; `dos horas por día`; `totalmente voluntario`; `levantarse a las cuatro de la mañana y acostarse a las 11 o 12`; `cambiar juntos el sistema`; `1977`; `México, 1975` | <https://human.libretexts.org/Courses/Saint_Mary's_College_(Notre_Dame_IN)/Aprende_Espanol_con_Libretexts_(Learn_Spanish_with_Libretexts)/Conversacion_mujeres/03_Domitila_Barrios/7_Domitila_Todo> | 2026-12-29 | confirmed |
| domitila-barrios | `1937`; `2012` | <https://monthlyreview.org/domitila-barrios-de-chungara-1937-2012/> | 2026-12-29 | confirmed |
| mary-seacole | quotation, character by character; `cholera`; `War Office`; `Quartermaster-General's department`; `Medical Department`; `Crimean Fund`; `one cold evening`; `prejudices against colour`; `prayed aloud for help`; `night's rest`; `BRITISH HOTEL`; `mess table and comfortable quarters`; `invested in medicines`; `from an anchor down to a needle` | <https://www.gutenberg.org/ebooks/23031> | 2026-12-29 | confirmed |
| mary-seacole | `1805-1881` | <https://id.loc.gov/authorities/names/label/Seacole%2C%20Mary%2C%201805-1881> | 2026-12-29 | confirmed |
| wangari-maathai | quotation, character by character; `fetch water for my mother`; `frogs' eggs, believing they were beads`; `thousands of tadpoles`; `the stream has dried up` | <https://www.nobelprize.org/prizes/peace/2004/maathai/lecture/> | 2026-12-29 | confirmed |
| wangari-maathai | `1 April 1940`; `25 September 2011`; `Kenya` | <https://www.nobelprize.org/prizes/peace/2004/maathai/facts/> | 2026-12-29 | confirmed |
| leymah-gbowee | quotation, character by character; `Early 2003, seven of us women`; `10 United States dollars`; `over 50 communities`; `we fasted when water was unaffordable`; `stood under the rain and the sun with our children`; `confronting warlords`; `in the name of women who continue to work` | <https://www.nobelprize.org/uploads/2018/06/gbowee-lecture_en.pdf> | 2026-12-29 | confirmed |
| leymah-gbowee | `1 February 1972`; `Christian and Muslim women`; `instrumental in pressuring President Charles Taylor` | <https://www.nobelprize.org/prizes/peace/2011/gbowee/facts/> | 2026-12-29 | confirmed |
| halide-edib | quotation, character by character; `Welcome, O Ramazan`; `shoulders of the tallest man in the crowd`; `thousands of men sat`; `thousands fall and rise`; `1885-1908`; imprint page of the scan reads 1923; `It sounds strange to write in 1925` | <https://archive.org/details/in.ernet.dli.2015.31708> | 2026-12-29 | confirmed |
| halide-edib | `1885-1964` | <https://id.loc.gov/authorities/names/label/Ad%C4%B1var%2C%20Halide%20Edib%2C%201885-1964> | 2026-12-29 | confirmed |
| halide-edib | birth year `1884` | <https://www.ktb.gov.tr/EN-118055/adivar-halide-edip.html> | 2026-12-29 | confirmed |
| halide-edib | birth year 1883 or 1884 | <https://www.encyclopedia.com/women/dictionaries-thesauruses-pictures-and-press-releases/adivar-halide-edib-c-1884-1964> | 2026-12-29 | confirmed |
| halide-edib | John Murray edition dated `1926` | <https://openlibrary.org/search.json?q=memoirs+halide+edib> | 2026-12-29 | confirmed |
| maryam-mirzakhani | quotation, character by character; `I am a slow thinker`; `clean up my ideas`; `on top of a hill`; quotation read on the rendered page 12, because text extraction mixes the two columns | <https://www.claymath.org/library/annual_report/ar2008/08Interview.pdf> | 2026-12-29 | confirmed |
| maryam-mirzakhani | `1977`; `2017` | <https://mathshistory.st-andrews.ac.uk/Biographies/Mirzakhani/> | 2026-12-29 | confirmed |
| anandibai-joshee | quotation, character by character; `born in her fourteenth year`; `lived about ten days`; `did not have a competent physician`; `Hindu lady doctors`; `throw pebbles at me`; `laughing`; `change in my customs and manners, food or dress`; `massive bracelets`; `Appointed June 1st, 1886`; `Kolhapur`; `Feb. 26th, 1887`; `ROBERTS BROTHERS`; `1888` | <https://archive.org/details/lifeofdranandaba00dall> | 2026-12-29 | confirmed |
| anandibai-joshee | `March 31, 1865`; `February 26, 1887`; `Kalyan`; `graduated in 1886` | <https://blogs.loc.gov/international-collections/2020/03/anandibai-joshee-the-first-indian-woman-to-earn-a-medical-degree-in-the-united-states/> | 2026-12-29 | confirmed |
| bahinabai | quotation, character by character; `1628`; `1700`; `black as coal`; `only one to feed it with grass`; `the calf would follow me`; `the calf also placed`; `A calf can pray`; `worshipper of Hari in a former birth`; `fed me with nectar`; `whispered a mantra`; `stricken ill`; `My husband repented`; `very form I now saw`; `1929` | <https://archive.org/details/in.ernet.dli.2015.61668> | 2026-12-29 | confirmed |
| malala-yousafzai | quotation, character by character; `decorate our hands with henna`; `mathematical formulas and equations`; `neat and tidy school uniforms`; `I was just ten that more than 400 schools`; `Girls were stopped from going to school`; `very first word of the Holy Quran`; `school bus in 2012`; `annoying bossy sister` | <https://www.nobelprize.org/prizes/peace/2014/yousafzai/lecture/> | 2026-12-29 | confirmed |
| malala-yousafzai | `12 July 1997`; `Swat Valley` | <https://www.nobelprize.org/prizes/peace/2014/yousafzai/facts/> | 2026-12-29 | confirmed |
| li-qingzhao | quotation, character by character; `建中辛巳`; `質衣，取半千錢`; `相國寺`; `第幾頁第幾行`; `至茶傾覆懷中`; `載書十五車`; `金人陷青州`; `建炎戊申`; `八月十八日`; `為後世好古博雅者之戒` | <https://zh.wikisource.org/zh-hant/金石錄後序_(李清照)> | 2026-12-29 | confirmed |
| li-qingzhao | `Ronald Egan`; `probably written in 1134`; `[1101]`; `pawn some clothes`; `Xiangguo Monastery`; `fifteen carts of books`; `splattered the front of my gown` | <https://warwick.ac.uk/fac/arts/modernlanguages/news/events/fallingskies/human/li_qingzhao_afterword_and_poems.pdf> | 2026-12-29 | confirmed |
| li-qingzhao | `1084`; `1155` | <https://poets.org/poet/li-qingzhao> | 2026-12-29 | confirmed |
| li-qingzhao | `1081-approximately 1141` | <https://id.loc.gov/authorities/names/label/Li%2C%20Qingzhao%2C%201081-approximately%201141> | 2026-12-29 | confirmed |
| yosano-akiko | quotation, character by character; `産屋物語`; `1909`; `男が憎い`; `初声を挙げる`; `赦してやる`; `二六新` | <https://www.aozora.gr.jp/cards/000885/files/3317_48836.html> | 2026-12-29 | confirmed |
| yosano-akiko | `1878-12-07`; `1942-05-29` | <https://www.aozora.gr.jp/index_pages/person885.html> | 2026-12-29 | confirmed |
| kartini | quotation, character by character; `25 May, 1899`; `Mejuffrouw Zeehandelaar`; `Four long years`; `Dutch books`; `Have I the right to break the hearts of those`; `to stand alone, to study`; `to be obliged to marry`; `opened a school at home for little girls`; `married in 1903`; `great happiness`; `four days after the birth of her son` | <https://www.gutenberg.org/ebooks/34647> | 2026-12-29 | confirmed |
| kartini | `1879`; `1904` | <https://www.encyclopedia.com/women/encyclopedias-almanacs-transcripts-and-maps/kartini-1879-1904> | 2026-12-29 | confirmed |
| gulzhan-kokbayeva | quotation, character by character; `Breaking new ground, she rides ahead`; `age 27`; `only female engineer`; `my uniform was too large`; `boots were very heavy`; `not taken seriously`; `assess a situation calmly`; `2014` | <https://eca.unwomen.org/en/news/stories/2014/08/woa-kazakhstan-gulzhan-kokbayeva> | 2026-12-29 | confirmed |
| liliuokalani | quotation, character by character; `write music, after drawing for myself the lines of the staff`; `voice alone`; `misprision of treason`; `to the city of Chicago`; `in the bits of newspaper`; `canary-birds`; `crochet-work`; `attending to my ferns`; `6th of September`; `regular devotions`; `had never to me looked so charming`; `LEE AND SHEPARD`; `1898`; `Though I was still not allowed to have newspapers` | <https://archive.org/details/hawaiisstorybyh00lili> | 2026-12-29 | confirmed |
| liliuokalani | `1838-1917` | <https://id.loc.gov/authorities/names/label/Liliuokalani%2C%20Queen%20of%20Hawaii%2C%201838-1917> | 2026-12-29 | confirmed |
| liliuokalani | `she would be Hawaii's last monarch` | <https://www.archives.gov/education/lessons/hawaii-petition> | 2026-12-29 | confirmed |
| ruby-payne-scott | opened in a browser, because the page is drawn by JavaScript: born 28 May 1912, died 25 May 1981; married 8 September 1944; CSIRO officially told in 1950; permanent position lost; left in 1951 expecting her first child; shorts; taught from 1963 to 1974 | <https://adb.anu.edu.au/biography/paynescott-ruby-violet-15036> | 2026-12-29 | confirmed |
| ruby-payne-scott | quotation, character by character; `three of the five categories of solar bursts`; `pay equality`; `smoke at work`; `neglected to inform CSIRO when she got married in 1944`; `aware in 1950`; `resigned in 1951`; `no provisions for maternity leave` | <https://www.atnf.csiro.au/?p=10117> | 2026-12-29 | confirmed |
| ruby-payne-scott | `1912 - 1981`; `shorts`; `In 1961 she returned to the workforce`; `mathematics and science` | <https://womenaustralia.info/leaders/biogs/WLE0692b.htm> | 2026-12-29 | confirmed |
| unpaid-care-out-of-labour-force | read in the PDF, pp. 2-3: `748 million people aged 15 and above (708 million women and 40 million men)` | <https://www.ilo.org/sites/default/files/2024-10/GEDI-STAT%20brief_formatted_28.10.24_final.pdf> | 2026-12-29 | confirmed |
| unpaid-care-hours-world | read in the PDF, p. 43: `64 countries`; `76.2 per cent` | <https://www.ilo.org/sites/default/files/wcmsp5/groups/public/%40dgreports/%40dcomm/%40publ/documents/publication/wcms_633135.pdf> | 2026-12-29 | confirmed |
| time-use-bolivia-2001 | value and year: `23.11926`; `12.13362`; `"date":"2001"` | <https://api.worldbank.org/v2/country/BOL/indicator/SG.TIM.UWRK.FE;SG.TIM.UWRK.MA?source=2&format=json&date=2001> | 2026-12-29 | confirmed |
| earnings-ratio-us-2024 | value and year: `80.9 percent`; `82.7 percent` | <https://www.census.gov/library/publications/2025/demo/p60-286.html> | 2026-12-29 | confirmed |
| pay-gap-eu-2024 | value and year: `11.1`; `2024` | <https://ec.europa.eu/eurostat/api/dissemination/statistics/1.0/data/sdg_05_20?format=JSON&geo=EU27_2020&lang=EN> | 2026-12-29 | confirmed |
| women-in-parliaments-world | opened in a browser: 12 082 of 43 995 seats, 27.5 per cent, 1 January 2026 | <https://data.ipu.org/women-averages/?date_year=2026&date_month=01> | 2026-12-29 | confirmed |
| female-basic-wage-australia-1950 | read in the PDF, p. 78: `fixed a new basic weekly wage for adult females at 75 per cent, of the corresponding male rate`; `December, 1950` | <https://www.ausstats.abs.gov.au/ausstats/free.nsf/0/C9555B6D1348F30ACA25748E0005A622/$File/61010_1955_CHAPTER3_WAGES_AND_HOURS.pdf> | 2026-12-29 | confirmed (Internet Archive copy of 2026-06-14) |
| women-in-management-us-2025 | value and year: `44.059`; `"date":"2025"` | <https://api.worldbank.org/v2/country/USA/indicator/SL.EMP.SMGT.FE.ZS?source=2&format=json&date=2025> | 2026-12-29 | confirmed |
| violence-lifetime-world | read in the PDF, pp. xxviii and 45: `30.4%`; `840 million`; `15 years` | <https://www.who.int/publications/i/item/9789240116962> | 2026-12-29 | confirmed |
| women-avoid-places-eu | value and year: `83 % of women and 58 % of men`; `16-29 years` | <https://fra.europa.eu/sites/default/files/fra_uploads/fra-2021-crime-safety-victims-rights_en.pdf> | 2026-12-29 | confirmed |
| water-collection-world | read in the PDF, p. 18: `seven out of ten households using sources located off premises`; `63%`; `7%` | <https://washdata.org/reports/jmp-2023-wash-households> | 2026-12-29 | confirmed |
| childless-at-45-england-wales | value and year: `18%`; `1975` | <https://www.ons.gov.uk/peoplepopulationandcommunity/birthsdeathsandmarriages/conceptionandfertilityrates/bulletins/childbearingforwomenbornindifferentyearsenglandandwales/2020> | 2026-12-29 | confirmed |
| maternal-deaths-world | read in the PDF, p. 35: `260 000 (UI 230 000 to 309 000) maternal deaths occurred in 2023` | <https://www.who.int/publications/i/item/9789240108462> | 2026-12-29 | confirmed |
| maternal-mortality-ratio-india | value and year: `"value":80`; `"date":"2023"` | <https://api.worldbank.org/v2/country/IND/indicator/SH.STA.MMRT?format=json&date=2023> | 2026-12-29 | confirmed |
| married-by-18-india | value and year: `22.3`; `"date":"2021"` | <https://api.worldbank.org/v2/country/IND/indicator/SP.M18.2024.FE.ZS?format=json&date=2021> | 2026-12-29 | confirmed |
| literacy-pakistan-2025 | value and year: `50.97`; `71.25` | <https://api.worldbank.org/v2/country/PAK/indicator/SE.ADT.LITR.FE.ZS;SE.ADT.LITR.MA.ZS?source=2&format=json&date=2025> | 2026-12-29 | confirmed |
| life-expectancy-world-2024 | value and year: `75.97`; `71.11` | <https://api.worldbank.org/v2/country/WLD/indicator/SP.DYN.LE00.FE.IN;SP.DYN.LE00.MA.IN?source=2&format=json&date=2024> | 2026-12-29 | confirmed |
| women-80-plus-2025 | value and year: `103460276` | <https://api.worldbank.org/v2/country/WLD/indicator/SP.POP.80UP.FE?format=json&date=2025> | 2026-12-29 | confirmed |
