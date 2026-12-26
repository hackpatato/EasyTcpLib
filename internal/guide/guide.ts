// Progressive enhancements for both static pages, including file:// previews.
(() => {
    const tr = document.documentElement.lang === "tr";
    const choose = (en: string, turkish: string) => tr ? turkish : en;
    const sections = [...document.querySelectorAll<HTMLElement>("article section")];
    const links = document.querySelectorAll<HTMLAnchorElement>("nav a");
    const languages = document.querySelectorAll<HTMLAnchorElement>(".languages a");
    const menu = document.querySelector<HTMLDetailsElement>(".mobile-menu")!;
    const search = document.querySelector<HTMLButtonElement>("#search")!;
    const finder = document.querySelector<HTMLDialogElement>("#finder")!;
    const input = finder.querySelector("input")!;
    const results = document.querySelector<HTMLElement>("#results")!;

    let current = "";
    function trackSection() {
        const visible = sections.filter(s => s.getBoundingClientRect().top <= 145);
        const end = window.scrollY + innerHeight >= document.documentElement.scrollHeight - 2;
        const id = (end ? sections.at(-1) : visible.at(-1))?.id || "";
        if (current === id) return;
        current = id;
        for (const a of links) {
            if (a.hash === "#" + id) a.setAttribute("aria-current", "location");
            else a.removeAttribute("aria-current");
        }
        for (const a of languages) a.hash = id;
    }
    window.addEventListener("scroll", trackSection, {passive: true});
    window.addEventListener("resize", trackSection);
    window.addEventListener("load", trackSection);
    menu.addEventListener("click", event => {
        if (event.target instanceof Element && event.target.closest("a")) menu.open = false;
    });

    type Topic = {id: string, title: string, words: string, group: string};
    const normalize = (text: string) => text.toLowerCase().normalize("NFD")
        .replace(/\p{M}/gu, "").replaceAll("ı", "i");
    const topics: Topic[] = [];
    for (const section of sections) {
        const title = section.querySelector("h2")!.textContent!;
        topics.push({id: section.id, title, group: "", words: normalize(section.textContent!)});
        section.querySelectorAll<HTMLElement>("dt, summary, h3").forEach((el, i) => {
            el.id ||= section.id + "-" + i;
            const label = el.textContent!;
            topics.push({id: el.id, title: label, group: title,
                words: normalize(label + " " + (el.nextElementSibling?.textContent ?? ""))});
        });
    }

    function revealTarget() {
        const target = document.getElementById(location.hash.slice(1));
        const details = target?.closest("details");
        if (details && target) {
            details.open = true;
            target.scrollIntoView();
        }
    }
    window.addEventListener("hashchange", revealTarget);
    revealTarget();

    function listTopics() {
        const term = normalize(input.value.trim());
        const matches = topics.filter(topic => term ? topic.words.includes(term) : !topic.group);
        const rank = (topic: Topic) => Number(normalize(topic.title).includes(term));
        matches.sort((a, b) => rank(b) - rank(a));
        results.replaceChildren();
        for (const topic of matches) {
            const link = document.createElement("a");
            link.href = "#" + topic.id;
            link.textContent = topic.title;
            const hint = document.createElement("small");
            hint.textContent = topic.group || "↗";
            link.append(hint);
            link.onclick = () => {
                finder.close();
                if (link.hash === location.hash) revealTarget();
            };
            results.append(link);
        }
        if (!matches.length) results.textContent = choose("No results", "Sonuç bulunamadı");
        results.scrollTop = 0;
    }
    search.hidden = false;
    search.onclick = () => {
        input.value = "";
        listTopics();
        finder.showModal();
        input.focus();
    };
    input.oninput = listTopics;
    finder.querySelector("form")!.onsubmit = event => {
        if (event.submitter) return;
        event.preventDefault();
        results.querySelector("a")?.click();
    };
    finder.onkeydown = event => {
        const options = [input, ...results.querySelectorAll("a")];
        const pos = options.findIndex(el => el === document.activeElement);
        if (event.key === "Enter" && pos === 0) {
            event.preventDefault();
            results.querySelector("a")?.click();
        }
        if (event.key === "ArrowDown" || event.key === "ArrowUp") {
            event.preventDefault();
            const step = event.key === "ArrowDown" ? 1 : -1;
            options[(pos + step + options.length) % options.length].focus();
        }
    };
    document.addEventListener("keydown", event => {
        if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "k") {
            event.preventDefault();
            if (!finder.open) search.click();
        }
    });

    for (const pre of document.querySelectorAll("pre")) {
        const code = pre.querySelector("code")!;
        const text = code.textContent!;
        let bar = pre.previousElementSibling;
        if (!bar?.classList.contains("label")) {
            bar = document.createElement("div");
            bar.className = "label";
            bar.textContent = /^(package |func |import )/.test(text) ? "Go" : "Bash";
            pre.before(bar);
        }
        const button = document.createElement("button");
        button.type = "button";
        const label = choose("Copy", "Kopyala");
        button.textContent = label;
        button.onclick = async () => {
            try {
                await navigator.clipboard.writeText(text);
                button.textContent = choose("Copied!", "Kopyalandı!");
            } catch {
                const range = document.createRange();
                range.selectNodeContents(code);
                const selection = window.getSelection();
                selection?.removeAllRanges();
                selection?.addRange(range);
                button.textContent = "Ctrl / ⌘ + C";
            }
            window.setTimeout(() => button.textContent = label, 2000);
        };
        bar.append(button);
    }
})();
