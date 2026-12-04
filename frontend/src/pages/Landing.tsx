import { useEffect, useState } from "react"
import { Link } from "react-router-dom"
import { Lock, Check, Mail, Video, ShieldCheck, Ban } from "lucide-react"
import { SKILLS } from "@/lib/skills"
import { SiteNav, FooterDirectory, Arrow } from "@/components/SiteChrome"

const FAQ = [
    {
        q: "Це справді безкоштовно?",
        a: "Навчання й обмін хвилинами — безкоштовні, і гроші між користувачами не ходять узагалі. Одразу після реєстрації на баланс надходить 120 хвилин, тому почати вчитися можна ще до свого першого заняття. Окремо є необовʼязкова підписка Synapse PRO з бонусними хвилинами — вона ще в розробці, і без неї платформа працює повністю.",
    },
    {
        q: "Я нічого не вмію на рівні викладача. Мені тут місце?",
        a: "Так. Достатньо знати щось краще за того, хто хоче цьому навчитися. Восьмикласник може підтягнути п'ятикласника з математики, а той, хто рік грає на гітарі, — показати новачку перші акорди. Це вже повноцінний обмін.",
    },
    {
        q: "Що таке волонтерські години і де вони потрібні?",
        a: "Це час, який ти витратив, навчаючи інших. Його можна згадати в мотиваційному листі при вступі або додати до портфоліо як приклад соціальної активності.",
    },
    {
        q: "Чи безпечно це для дитини?",
        a: "Заняття проходять онлайн у Google Meet, тому зустрічатися особисто з незнайомими людьми не потрібно. Оголошення та повідомлення перевіряє ШІ-модерація, а будь-якого користувача можна заблокувати або поскаржитися на нього. Переказувати реальні гроші на платформі заборонено правилами.",
    },
    {
        q: "Скільки коштує одне заняття?",
        a: "Ціну у хвилинах встановлює сам ментор. Типове заняття — 60 хвилин: година твого часу за годину його часу.",
    },
    {
        q: "Як зареєструватися?",
        a: "Через Google, електронну пошту або Telegram — обирай, що зручніше. Реєстрація займає менше хвилини й не потребує жодних платіжних даних.",
    },
]

const faqSchema = {
    "@context": "https://schema.org",
    "@type": "FAQPage",
    mainEntity: FAQ.map((f) => ({
        "@type": "Question",
        name: f.q,
        acceptedAnswer: { "@type": "Answer", text: f.a },
    })),
}

const TRUST = [
    {
        Icon: Lock,
        title: "Хвилини заморожені до підтвердження",
        text: "Поки обидві сторони не підтвердили заняття, хвилини ніхто не отримує. Ніхто не зникне з чужим балансом.",
    },
    {
        Icon: Video,
        title: "Зустрічі лише онлайн",
        text: "Заняття проходять у Google Meet, тож бачитися особисто з незнайомими людьми не потрібно.",
    },
    {
        Icon: ShieldCheck,
        title: "Оголошення перевіряє ШІ-модерація",
        text: "Нові оголошення перевіряє ШІ й прибирає ті, що порушують правила.",
    },
    {
        Icon: Ban,
        title: "Блокування й скарги",
        text: "Будь-кого можна заблокувати або поскаржитися. Прохання переказати реальні гроші порушує правила.",
    },
]

const reduced = () => typeof window !== "undefined" && window.matchMedia("(prefers-reduced-motion: reduce)").matches

/** Вікно застосунку в герої: заняття з алгебри проходить шлях «заморожено → підтверджено» двічі й зупиняється. */
function HeroApp() {
    const [step, setStep] = useState(() => (reduced() ? 2 : 0))
    useEffect(() => {
        if (reduced()) return
        const plan: [number, number][] = [[1, 2400], [2, 500], [0, 3000], [1, 2400], [2, 500]]
        let t = 0
        const ids = plan.map(([s, d]) => ((t += d), window.setTimeout(() => setStep(s), t)))
        return () => ids.forEach(clearTimeout)
    }, [])
    const done = step === 2

    return (
        <div className="lp-app" data-ui role="img" aria-label="Вікно Synapse: заняття з алгебри, 60 хвилин заморожені, поки обидва не підтвердять, після підтвердження баланс ментора зростає зі 120 до 180 хвилин">
            <div className="lp-app__bar">
                <b>synapse</b>
                <span className="lp-swap">
                    <span className="lp-chip" data-on={!done}>Баланс 120 хв</span>
                    <span className="lp-chip lp-chip--ok" data-on={done}>Баланс 180 хв</span>
                </span>
            </div>
            <div className="lp-app__body">
                <div className="lp-app__list">
                    <div className="lp-app__row" data-active="true">
                        <span>Алгебра: квадратні рівняння</span><span>60 хв</span>
                        <small>Ти навчаєш Максима, 8 клас</small>
                    </div>
                    <div className="lp-app__row">
                        <span>Розмовна англійська</span><span>45 хв</span>
                        <small>Ти вчишся в Олени</small>
                    </div>
                    <div className="lp-app__row">
                        <span>Перші акорди на гітарі</span><span>30 хв</span>
                        <small>Шукаєш ментора</small>
                    </div>
                    <div className="lp-app__row">
                        <span>Python з нуля</span><span>60 хв</span>
                        <small>Ти навчаєш Ірину, 10 клас</small>
                    </div>
                </div>
                <div className="lp-app__deal">
                    <h3>Алгебра: квадратні рівняння</h3>
                    <p className="lp-app__meta">Максим, 8 клас. Google Meet, четвер о 17:00</p>
                    <span className="lp-swap" style={{ justifyItems: "start" }}>
                        <span className="lp-chip lp-chip--pen" data-on={!done}><Lock size={13} aria-hidden="true" /> 60 хв чекають підтвердження</span>
                        <span className="lp-chip lp-chip--ok" data-on={done}><Check size={14} aria-hidden="true" /> Підтверджено, +60 хв тобі</span>
                    </span>
                    <div className="lp-app__actions">
                        <span className="lp-app__btn" data-pressed={step === 1} style={{ display: "inline-flex", alignItems: "center" }}>
                            {done ? "Заняття зараховано" : "Підтвердити заняття"}
                        </span>
                        <span className="lp-app__meta">Максим уже підтвердив</span>
                    </div>
                    <div className="lp-app__msg">
                        <b>Максим</b>
                        <p>Дякую! Дискримінант нарешті зрозумів. Наступного тижня розберемо теорему Вієта?</p>
                    </div>
                </div>
            </div>
        </div>
    )
}

/** Три способи входу, як на сторінці реєстрації */
function SignInOptions() {
    return (
        <nav className="lp-signin" aria-label="Способи реєстрації">
            <Link to="/register?method=google"><img src="/icons/google-icon.svg" alt="" width="20" height="20" /> Google</Link>
            <Link to="/register?method=telegram"><img src="/icons/telegram.svg" alt="" width="20" height="20" /> Telegram</Link>
            <Link to="/register?method=email"><Mail size={20} aria-hidden="true" /> Пошта</Link>
        </nav>
    )
}

export default function Landing() {
    return (
        <div className="lp">
            <title>Synapse: обмін уроками між учнями без грошей</title>
            <meta name="description" content="Synapse — українська платформа неформальної освіти з Ірпеня. Навчай інших тому, що знаєш: математиці, англійській, програмуванню — і витрачай зароблені хвилини на власне навчання. Без грошей: розраховуєшся часом." />
            <link rel="canonical" href="https://synapse.tel/" />
            <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(faqSchema) }} />

            <SiteNav />

            <main id="top">
                <section className="hero lp-hero" data-enter>
                    <div className="wrap lp-wrap">
                    <div className="hero-text lp-enter">
                        <p className="lp-hero__note" style={{ ["--i" as string]: 0 }}>120 хвилин на балансі одразу після реєстрації</p>
                        <h1 style={{ ["--i" as string]: 1 }}>Обмін уроками між учнями, без грошей</h1>
                        <p className="hero__lead lp-lead" style={{ ["--i" as string]: 2 }}>
                            Навчи когось того, що знаєш сам, і отримай хвилини. Витрать їх на заняття в іншого
                            ментора: година твого часу за годину чужого.
                        </p>
                        <div className="lp-btn-row" style={{ ["--i" as string]: 3 }}>
                            <Link to="/register" className="btn lp-btn lp-btn--primary">Створити акаунт <Arrow /></Link>
                            <a href="#yak-pracuye" className="btn lp-btn lp-btn--secondary">Подивитися, як це працює</a>
                        </div>
                        <div className="hero__window frame lp-hero__sheet lp-sheet-ground" data-visual style={{ ["--i" as string]: 4 }}>
                            <HeroApp />
                        </div>
                    </div>
                    </div>
                </section>

                <section id="napryamky" className="lp-sec" style={{ ["--hm" as string]: 2 }}>
                    <div className="wrap lp-wrap">
                        <h2>Чого вчать одне одного на Synapse. <span className="muted">Свій напрямок можна додати.</span></h2>
                        <nav className="lp-dirs" aria-label="Напрямки">
                            {SKILLS.map((s) => (
                                <Link key={s.slug} to={`/skills/${s.slug}`}>{s.name}<Arrow /></Link>
                            ))}
                        </nav>
                        <p className="lp-dirs__note">
                            Платформа молода, тож більшість напрямків ще чекають на першого ментора. Займеш вільну
                            нішу — і перші учні знайдуть саме тебе.
                        </p>
                    </div>
                </section>

                <section id="yak-pracuye" className="lp-sec" style={{ ["--hm" as string]: 2 }}>
                    <div className="wrap lp-wrap">
                        <h2>Як рахуються хвилини. <span className="muted">Гроші між учнями не ходять.</span></h2>
                        <ol className="lp-steps">
                            <li className="lp-card">
                                <div className="lp-card__ui" data-ui aria-hidden="true">
                                    <div className="lp-field"><small>Що навчиш</small><span>Алгебра, 7–9 клас</span></div>
                                    <div className="lp-field"><small>Ціна заняття</small><span>60 хв</span></div>
                                    <div className="lp-field"><small>Де</small><span>Google Meet</span></div>
                                </div>
                                <span className="lp-card__n">Крок 1</span>
                                <h3>Опиши, чого можеш навчити</h3>
                                <p className="lp-soft">Предмет, клас чи рівень і ціна заняття у хвилинах. Ціну ставиш сам, типове заняття — 60 хвилин.</p>
                            </li>
                            <li className="lp-card">
                                <div className="lp-card__ui" data-ui aria-hidden="true">
                                    <span className="lp-chip lp-chip--pen" style={{ alignSelf: "flex-start" }}><Lock size={13} /> 60 хв заморожено</span>
                                    <div className="lp-field"><small>Ти</small><span><Check size={15} style={{ display: "inline", color: "#1d6b34" }} /> підтвердив</span></div>
                                    <div className="lp-field"><small>Максим</small><span><Check size={15} style={{ display: "inline", color: "#1d6b34" }} /> підтвердив</span></div>
                                </div>
                                <span className="lp-card__n">Крок 2</span>
                                <h3>Проведи заняття онлайн</h3>
                                <p className="lp-soft">Учень відгукується, ви домовляєтесь про час і зустрічаєтесь у Google Meet. Хвилини чекають, поки обидва не підтвердять.</p>
                            </li>
                            <li className="lp-card">
                                <div className="lp-card__ui" data-ui aria-hidden="true">
                                    <small className="muted">Баланс</small>
                                    <span className="lp-big">180 хв</span>
                                    <small className="muted">+60 хв за урок з алгебри</small>
                                </div>
                                <span className="lp-card__n">Крок 3</span>
                                <h3>Витрать хвилини на своє навчання</h3>
                                <p className="lp-soft">Зароблені хвилини йдуть на заняття в інших менторів: годину навчив, годину вчишся сам.</p>
                            </li>
                        </ol>
                    </div>
                </section>

                <section id="bezpeka" className="lp-sec lp-dark" style={{ ["--hm" as string]: 2 }}>
                    <div className="wrap lp-wrap">
                        <h2>Що захищає учня і його хвилини.</h2>
                        <ul className="lp-trust">
                                {TRUST.map(({ Icon, ...f }) => (
                                <li key={f.title}>
                                    <Icon size={32} strokeWidth={1.6} aria-hidden="true" />
                                    <h3>{f.title}</h3>
                                    <p>{f.text}</p>
                                </li>
                            ))}
                        </ul>
                    </div>
                </section>

                <section id="faq" className="lp-sec lp-g2" style={{ ["--h" as string]: 2, ["--hm" as string]: 2 }}>
                    <div className="wrap lp-wrap">
                        {/* Два екрани по три питання: другий починається на своєму екрані */}
                        {[FAQ.slice(0, 3), FAQ.slice(3)].map((group, g) => (
                            <div key={g}>
                                {g === 0 && <h2>Питання батьків і учнів.</h2>}
                                <div className="lp-faq">
                                    {group.map((f) => (
                                        <div key={f.q}>
                                            <div className="lp-faq__q">
                                                <h3>{f.q}</h3>
                                                {f.q === "Як зареєструватися?" && <SignInOptions />}
                                            </div>
                                            <p>{f.a}</p>
                                        </div>
                                    ))}
                                </div>
                            </div>
                        ))}
                    </div>
                </section>
            </main>

            <footer className="closing lp-closing">
                <div className="wrap lp-wrap">
                    <div className="lp-close">
                        <h2 className="lp-close__title">Почни зі 120 хвилин на балансі.</h2>
                        <div className="lp-btn-row">
                            <Link to="/register" className="btn lp-btn lp-btn--primary">Створити акаунт <Arrow /></Link>
                        </div>
                    </div>
                    <FooterDirectory />
                </div>
            </footer>
        </div>
    )
}
