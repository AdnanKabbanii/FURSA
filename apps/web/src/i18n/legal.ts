import type { Locale } from "./config";

// Policy copy describes what the running code does today. Update it when
// processors, retention or billing change. Arabic needs native legal review.
export type LegalSection = { title: string; body: string[] };
export type LegalDoc = { title: string; lead: string; updated: string; sections: LegalSection[] };
export type LegalCopy = {
  privacy: LegalDoc;
  terms: LegalDoc;
  ui: { updatedLabel: string; contactTitle: string; contactBody: string; operator: string; related: string };
};

const en: LegalCopy = {
  ui: {
    updatedLabel: "Last updated",
    contactTitle: "Contact",
    contactBody: "Questions, access or deletion requests, and corrections:",
    operator: "Operated by",
    related: "Related",
  },
  privacy: {
    title: "Privacy policy",
    lead: "FURSA helps founders research a market before they invest. If you use someone else's copy, they operate it. If you run it yourself, you are the operator in this page. It describes what the current code collects, why, who processes it and what control you have.",
    updated: "10 November 2026",
    sections: [
      {
        title: "What we collect",
        body: [
          "Account data: your email address, a salted hash of your password (never the password itself) and your language preference.",
          "Your work: projects, ideas, assumptions, evidence notes, experiments and decisions that you type into your private workspace.",
          "Security and operations data: sign-in sessions with the device's browser description and IP address, and an audit log of sign-ins, password changes and similar account events.",
          "We do not ask for national IDs, bank or card numbers, or contact lists. Please do not enter personal details about third parties, such as interviewees, into free-text fields.",
        ],
      },
      {
        title: "How we use it",
        body: [
          "To run your account and workspace, keep it secure, send transactional email (verification and password reset) and produce the assessments you request.",
          "We do not sell your data, show advertising or build advertising profiles.",
          "Your private work stays inside your workspace. It never enters FURSA's shared research library unless you give separate, explicit permission and it passes review.",
        ],
      },
      {
        title: "AI processing",
        body: [
          "When you request an AI-assisted assessment, the evidence and text in that request are sent to a model provider (currently OpenAI, with Anthropic as a fallback) to produce the result. Assessments use only the evidence you and FURSA's reviewed library provide.",
          "Providers act as our processors under their own terms. We send only what an assessment needs and ask them not to use it to train models where their terms allow that setting.",
        ],
      },
      {
        title: "Public data and sources",
        body: [
          "Market context comes from public sources such as the World Bank, ILOSTAT and OpenStreetMap. It is not personal data about you. Map data is © OpenStreetMap contributors.",
          "The map snapshot on market pages shows only the figures we have collected; your visit does not send your data to those sources.",
        ],
      },
      {
        title: "Cookies and local storage",
        body: [
          "We set one strictly necessary session cookie when you sign in, so the service knows who you are. It is removed when you sign out or the session expires.",
          "We store your light or dark theme choice in your browser's local storage. We use no advertising or analytics cookies or trackers.",
        ],
      },
      {
        title: "Who else sees it",
        body: [
          "Only members of your workspace can see its projects.",
          "Service providers that host the application and database, deliver email and run AI models process data on our behalf. We choose providers for security and use them only to operate FURSA. We may disclose data if the law requires it.",
          "Your data may be processed outside your country. We will name the hosting region here once it is fixed.",
        ],
      },
      {
        title: "Retention and deletion",
        body: [
          "We keep your account and work while your account is active. You can ask us to delete your account and private data; we then remove it from live systems and queued work, and it leaves backups when they expire on the provider's schedule.",
          "We may keep a minimal record when the law requires it, or to show that a deletion was done.",
        ],
      },
      {
        title: "Your rights",
        body: [
          "You can ask to access, correct, export or delete your data, or to object to a use of it. Depending on where you live, such as Lebanon, Saudi Arabia or the UAE, local data-protection law may give you further rights. Contact us and we will answer.",
        ],
      },
      {
        title: "Security",
        body: [
          "Workspace access is checked on every request. Passwords are hashed, sign-in sessions can be revoked from your settings, and secrets stay on the server. No online service is perfectly secure; tell us at once if you suspect a problem.",
        ],
      },
      {
        title: "Children and changes",
        body: [
          "FURSA is a business tool and is not directed at children under 16.",
          "If we change this policy in a way that matters, we will update the date above and, for significant changes, tell account holders.",
        ],
      },
    ],
  },
  terms: {
    title: "Terms of use",
    lead: "These terms govern your use of FURSA. By creating an account or using the site, you agree to them. If you do not agree, please do not use the service.",
    updated: "10 November 2026",
    sections: [
      {
        title: "What FURSA is",
        body: [
          "FURSA is a research tool for founders. It collects public market context, organises your own evidence and assumptions, and offers AI-assisted assessments when the server has a model key. The software is released under the MIT licence. Features and coverage can change between copies.",
        ],
      },
      {
        title: "Not advice",
        body: [
          "FURSA provides research support only. Nothing on the site is financial, legal, tax or investment advice, and nothing is a guarantee that a business will succeed or make money.",
          "Market context describes an economy, a labour market or mapped places. It does not prove customer demand. A score is a research aid, never a probability of profitability. AI output can be wrong or incomplete and may be unreviewed; check it before you rely on it.",
        ],
      },
      {
        title: "Your account",
        body: [
          "You must give a valid email address, keep your password confidential and be at least 16 years old. You are responsible for activity under your account. Tell us promptly if you think it was used without permission.",
        ],
      },
      {
        title: "Your content",
        body: [
          "You keep ownership of what you put into FURSA. You give us a limited licence to store, process and display it, including by sending it to AI providers when you request an assessment, only to run the service for you.",
          "We will not add your private work to the shared library without your separate, explicit permission.",
          "You confirm that you have the right to submit your content and that it does not breach anyone's rights or the law. Do not enter personal data about third parties without a lawful basis.",
        ],
      },
      {
        title: "Acceptable use",
        body: [
          "Do not break the law, attempt to access another workspace or our systems without permission, probe or overload the service, scrape it at scale, or use it to harass, deceive or harm others. Do not use the output to present invented evidence as fact.",
          "We may suspend an account that breaks these terms or puts the service or other users at risk.",
        ],
      },
      {
        title: "Workspace limits",
        body: [
          "Free, Explorer, Founder and Studio are quotas stored for a workspace. This software does not take payment. A new workspace starts on Free. The operator of a copy can assign another quota with the set-plan command. If someone later charges for a hosted copy, that offer is theirs, not a charge from this project.",
        ],
      },
      {
        title: "Sources and third-party content",
        body: [
          "Public data keeps its owners' licences, shown on the data sources page. We check sources but cannot promise they are complete, current or error-free. Reports and data may be corrected or withdrawn.",
        ],
      },
      {
        title: "Software and data",
        body: [
          "The software and the original writing in the FURSA repository are under the MIT licence. See the LICENSE file. Figures from public sources keep the licence named on the data sources page. OpenStreetMap data is ODbL. You keep what you type into a workspace.",
        ],
      },
      {
        title: "Availability and liability",
        body: [
          "We work to keep FURSA running but provide it as is and as available, without promises about uptime, accuracy or fitness for a particular purpose. To the extent the law allows, we are not liable for indirect or consequential loss, lost profits, or decisions you make using the service. Nothing here limits liability that cannot be limited by law.",
        ],
      },
      {
        title: "Ending and changes",
        body: [
          "You can stop using FURSA and ask us to delete your account at any time. We may change or discontinue features, and may update these terms; we will change the date above and, for material changes, notify account holders. Continuing to use FURSA after a change means you accept it.",
        ],
      },
    ],
  },
};

const ar: LegalCopy = {
  ui: {
    updatedLabel: "آخر تحديث",
    contactTitle: "التواصل",
    contactBody: "للأسئلة وطلبات الاطّلاع أو الحذف والتصحيحات:",
    operator: "تشغيل",
    related: "صفحات ذات صلة",
  },
  privacy: {
    title: "سياسة الخصوصية",
    lead: "تساعد فرصة المؤسسين على دراسة السوق قبل أن يستثمروا. إن كنت تستخدم نسخة يشغّلها غيرك، فهو المشغّل. وإن شغّلتها بنفسك، فأنت المشغّل المقصود هنا. توضّح الصفحة ما يجمعه الكود الحالي ولماذا ومن يعالجه وما الذي تتحكم به.",
    updated: "10 تشرين الثاني/نوفمبر 2026",
    sections: [
      {
        title: "ما الذي نجمعه",
        body: [
          "بيانات الحساب: بريدك الإلكتروني، وبصمة مشفّرة لكلمة المرور (وليست كلمة المرور نفسها)، وتفضيل اللغة.",
          "عملك: المشاريع والأفكار والفرضيات وملاحظات الأدلة والتجارب والقرارات التي تكتبها في مساحة عملك الخاصة.",
          "بيانات الأمان والتشغيل: جلسات تسجيل الدخول مع وصف متصفح الجهاز وعنوان IP، وسجل تدقيق لعمليات الدخول وتغيير كلمة المرور وأحداث الحساب المشابهة.",
          "لا نطلب أرقام الهويات الوطنية ولا أرقام الحسابات المصرفية أو البطاقات ولا قوائم جهات الاتصال. نرجو ألا تُدخل بيانات شخصية عن أطراف ثالثة، مثل من تجري معهم المقابلات، في حقول النص الحر.",
        ],
      },
      {
        title: "كيف نستخدمها",
        body: [
          "لتشغيل حسابك ومساحة عملك وحمايتها، وإرسال رسائل البريد الضرورية (التحقق وإعادة تعيين كلمة المرور)، وإنتاج التقييمات التي تطلبها.",
          "لا نبيع بياناتك ولا نعرض إعلانات ولا نبني ملفات إعلانية.",
          "يبقى عملك الخاص داخل مساحة عملك. ولا يدخل مكتبة أبحاث فرصة المشتركة إلا بإذن منفصل وصريح منك وبعد مراجعته.",
        ],
      },
      {
        title: "معالجة الذكاء الاصطناعي",
        body: [
          "عند طلب تقييم بمساعدة الذكاء الاصطناعي تُرسل الأدلة والنصوص في الطلب إلى مزوّد نماذج (حالياً OpenAI، وAnthropic بديلاً) لإنتاج النتيجة. تعتمد التقييمات فقط على الأدلة التي تقدمها أنت ومكتبة فرصة المراجَعة.",
          "يعمل المزوّدون معالِجين لحسابنا وفق شروطهم. نرسل ما يحتاجه التقييم فقط، ونطلب ألا يُستخدم في تدريب النماذج حيثما تتيح شروطهم ذلك.",
        ],
      },
      {
        title: "البيانات العامة والمصادر",
        body: [
          "يأتي سياق السوق من مصادر عامة مثل البنك الدولي وILOSTAT وOpenStreetMap، وهو ليس بيانات شخصية عنك. بيانات الخرائط © المساهمون في OpenStreetMap.",
          "تعرض لقطة الخريطة في صفحات الأسواق الأرقام التي جمعناها فقط، ولا تُرسل زيارتك بياناتك إلى تلك المصادر.",
        ],
      },
      {
        title: "ملفات تعريف الارتباط والتخزين المحلي",
        body: [
          "نضع ملف جلسة واحداً ضرورياً عند تسجيل الدخول ليعرف النظام هويتك، ويُحذف عند تسجيل الخروج أو انتهاء الجلسة.",
          "نحفظ اختيارك للوضع الفاتح أو الداكن في التخزين المحلي لمتصفحك. لا نستخدم ملفات تعريف ارتباط أو أدوات تتبع إعلانية أو تحليلية.",
        ],
      },
      {
        title: "من يطّلع عليها غيرنا",
        body: [
          "لا يرى مشاريعك إلا أعضاء مساحة عملك.",
          "يعالج مزوّدو الخدمة الذين يستضيفون التطبيق وقاعدة البيانات ويوصلون البريد ويشغّلون النماذج البيانات نيابةً عنا. نختارهم لأمانهم ونستخدمهم لتشغيل فرصة فقط. وقد نكشف عن البيانات إذا اشترط القانون ذلك.",
          "قد تُعالج بياناتك خارج بلدك. سنذكر هنا منطقة الاستضافة بعد تحديدها.",
        ],
      },
      {
        title: "الاحتفاظ والحذف",
        body: [
          "نحتفظ بحسابك وعملك ما دام الحساب نشطاً. يمكنك أن تطلب حذف حسابك وبياناتك الخاصة؛ فنزيلها من الأنظمة الحية والمهام المنتظرة، وتخرج من النسخ الاحتياطية عند انتهائها وفق جدول المزوّد.",
          "قد نحتفظ بسجل أدنى عندما يوجب القانون ذلك، أو لإثبات تنفيذ الحذف.",
        ],
      },
      {
        title: "حقوقك",
        body: [
          "يمكنك أن تطلب الاطّلاع على بياناتك أو تصحيحها أو تصديرها أو حذفها، أو الاعتراض على استخدام معيّن لها. وقد يمنحك قانون حماية البيانات المحلي حقوقاً إضافية بحسب مكان إقامتك، مثل لبنان أو السعودية أو الإمارات. تواصل معنا وسنردّ عليك.",
        ],
      },
      {
        title: "الأمان",
        body: [
          "يُتحقق من صلاحية الوصول إلى مساحة العمل في كل طلب. تُخزَّن كلمات المرور مشفّرة، ويمكنك إنهاء جلسات الدخول من الإعدادات، وتبقى المفاتيح السرية على الخادم. لا توجد خدمة إلكترونية آمنة تماماً؛ أخبرنا فوراً إن شككت بمشكلة.",
        ],
      },
      {
        title: "الأطفال والتغييرات",
        body: [
          "فرصة أداة أعمال وليست موجّهة للأطفال دون 16 عاماً.",
          "إذا غيّرنا هذه السياسة تغييراً مهماً نحدّث التاريخ أعلاه، ونُعلم أصحاب الحسابات بالتغييرات الكبيرة.",
        ],
      },
    ],
  },
  terms: {
    title: "شروط الاستخدام",
    lead: "تنظّم هذه الشروط استخدامك لفرصة. بإنشاء حساب أو استخدام الموقع فإنك توافق عليها. وإن لم توافق فنرجو ألا تستخدم الخدمة.",
    updated: "10 تشرين الثاني/نوفمبر 2026",
    sections: [
      {
        title: "ما هي فرصة",
        body: [
          "فرصة أداة بحث للمؤسسين: تجمع سياق السوق العام، وتنظّم أدلتك وفرضياتك، وتقدّم تقييمات بمساعدة الذكاء الاصطناعي عندما يملك الخادم مفتاح نموذج. الشيفرة منشورة برخصة MIT. وقد تختلف الميزات والتغطية بين نسخة وأخرى.",
        ],
      },
      {
        title: "ليست استشارة",
        body: [
          "تقدّم فرصة دعماً للبحث فقط. لا شيء في الموقع استشارة مالية أو قانونية أو ضريبية أو استثمارية، ولا شيء ضمان لنجاح مشروع أو لربحه.",
          "يصف سياق السوق اقتصاداً أو سوق عمل أو أماكن مرسومة على الخريطة، ولا يثبت وجود طلب من العملاء. والدرجة أداة بحثية وليست احتمالاً للربحية. وقد يكون ناتج الذكاء الاصطناعي خاطئاً أو ناقصاً أو غير مراجَع، فتحقق منه قبل الاعتماد عليه.",
        ],
      },
      {
        title: "حسابك",
        body: [
          "عليك تقديم بريد إلكتروني صحيح، والحفاظ على سرية كلمة المرور، وأن يكون عمرك 16 عاماً على الأقل. وأنت مسؤول عن النشاط في حسابك. أخبرنا فوراً إن ظننت أنه استُخدم دون إذنك.",
        ],
      },
      {
        title: "محتواك",
        body: [
          "تبقى لك ملكية ما تُدخله في فرصة. وتمنحنا ترخيصاً محدوداً لتخزينه ومعالجته وعرضه، بما في ذلك إرساله إلى مزوّدي الذكاء الاصطناعي عند طلبك تقييماً، وذلك لتشغيل الخدمة لك فقط.",
          "لن نضيف عملك الخاص إلى المكتبة المشتركة دون إذن منفصل وصريح منك.",
          "تقرّ بأن لك الحق في تقديم محتواك وبأنه لا ينتهك حقوق أحد أو القانون. لا تُدخل بيانات شخصية عن أطراف ثالثة دون أساس قانوني.",
        ],
      },
      {
        title: "الاستخدام المقبول",
        body: [
          "لا تخالف القانون، ولا تحاول الوصول إلى مساحة عمل أخرى أو إلى أنظمتنا دون إذن، ولا تفحص الخدمة أو تثقلها، ولا تجمع محتواها بكميات كبيرة، ولا تستخدمها لمضايقة الآخرين أو خداعهم أو إيذائهم. ولا تستخدم الناتج لتقديم أدلة مختلقة على أنها حقائق.",
          "يحق لنا تعليق حساب يخالف هذه الشروط أو يعرّض الخدمة أو المستخدمين الآخرين للخطر.",
        ],
      },
      {
        title: "حدود مساحة العمل",
        body: [
          "الخطط المسماة مجاني ومستكشف ومؤسس واستوديو حصص تُحفظ لمساحة العمل. هذه الشيفرة لا تقبل الدفع. تبدأ مساحة العمل الجديدة على مجاني. يستطيع مشغّل النسخة تعيين حصة أخرى بأمر set-plan. إذا فرض أحدهم لاحقاً رسماً على نسخة مستضافة، فذلك عرضه هو، وليس تحصيلاً من هذا المشروع.",
        ],
      },
      {
        title: "المصادر ومحتوى الأطراف الثالثة",
        body: [
          "تحتفظ البيانات العامة برخص أصحابها الظاهرة في صفحة مصادر البيانات. نراجع المصادر لكننا لا نضمن اكتمالها أو حداثتها أو خلوّها من الأخطاء. وقد تُصحَّح التقارير والبيانات أو تُسحب.",
        ],
      },
      {
        title: "الشيفرة والبيانات",
        body: [
          "شيفرة فرصة والنصوص الأصلية في مستودعها منشورة برخصة MIT. راجع ملف LICENSE. وتحتفظ الأرقام المأخوذة من مصادر عامة بالترخيص المذكور في صفحة مصادر البيانات. بيانات OpenStreetMap برخصة ODbL. وما تكتبه في مساحة العمل يبقى لك.",
        ],
      },
      {
        title: "التوفر والمسؤولية",
        body: [
          "نعمل على إبقاء فرصة متاحة لكننا نقدمها كما هي ومتى توافرت، دون وعود بشأن الاستمرارية أو الدقة أو الملاءمة لغرض معيّن. وبالقدر الذي يسمح به القانون لا نتحمل الخسائر غير المباشرة أو التبعية ولا ضياع الأرباح ولا القرارات التي تتخذها اعتماداً على الخدمة. ولا شيء هنا يحدّ من مسؤولية لا يجوز قانوناً تحديدها.",
        ],
      },
      {
        title: "الإنهاء والتغييرات",
        body: [
          "يمكنك التوقف عن استخدام فرصة وطلب حذف حسابك في أي وقت. وقد نغيّر الميزات أو نوقفها، وقد نحدّث هذه الشروط؛ فنغيّر التاريخ أعلاه، ونُعلم أصحاب الحسابات بالتغييرات الجوهرية. ومتابعتك استخدام فرصة بعد التغيير تعني قبولك له.",
        ],
      },
    ],
  },
};

const copy: Record<Locale, LegalCopy> = { ar, en };
export function getLegal(locale: Locale): LegalCopy { return copy[locale]; }
