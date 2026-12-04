declare class Sender {
    private uuid;
    private destoried;
    constructor(uuid: string);
    destroy(): void;
    getUserId(): Promise<string>;
    getUserName(): Promise<string>;
    getChatId(): Promise<string>;
    getChatName(): Promise<string>;
    getMsgId(): Promise<string>;
    getPlatform(): Promise<string>;
    getBotId(): Promise<string>;
    getMsg(): Promise<string>;
    isAdmin(): Promise<boolean>;
    param(key: number | string): Promise<string>;
    setMsg(content: string): Promise<undefined>;
    resume(): Promise<undefined>;
    getAdapter(): Promise<Adapter>;
    listen(options?: {
        rules?: string[];
        timeout?: number;
        handle?: (s: Sender) => Promise<string | void> | string | void;
        listen_private?: boolean;
        listen_group?: boolean;
        allow_platforms?: string[];
        prohibit_platforms?: string[];
        allow_groups?: string[];
        prohibit_groups?: string[];
        allow_users?: string[];
        prohibit_users?: string[];
    }): Promise<Sender | undefined>;
    holdOn(str: string): string;
    reply(content: string): Promise<string>;
    doAction(options: Record<string, any>): Promise<any>;
    getEvent(): Promise<Record<string, any>>;
    pushAdmin(content: string, options?: PushAdminOptions): Promise<{
        platform: string;
        bot_id: string;
        user_id: string;
        message_id?: string;
        error?: string;
    }[]>;
}
declare class Bucket {
    #private;
    private name;
    constructor(name: string);
    get(key: string, defaultValue?: any): Promise<any>;
    set(key: string, value: any): Promise<{
        message?: string;
        changed?: boolean;
    }>;
    getAll(): Promise<Record<string, any>>;
    delete(key: string): Promise<{
        message?: string;
        changed?: boolean;
    }>;
    deleteAll(): Promise<undefined>;
    keys(): Promise<string[]>;
    count(): Promise<number>;
    buckets(): Promise<string[]>;
    watch(key: string, handle: (old: any, now: any, key: string) => StorageModifier | void): void;
    getName(): Promise<string>;
}
export interface SillyGirlUserBindings {
    qq: string;
    telegram: string;
    smallcat_openids: string[];
}
export interface SillyGirlUser {
    id: string;
    username: string;
    nickname: string;
    disabled: boolean;
    authorized: boolean;
    bindings: SillyGirlUserBindings;
    records?: SillyGirlUserFormRecord[];
}
export interface SillyGirlUserFormRecord {
    id: string;
    values: Record<string, any>;
    created_at: number;
    updated_at: number;
}
interface SillyGirlSchemaNode {
    __schemaNode: boolean;
    schema: Record<string, any>;
    title(value: string): SillyGirlSchemaNode;
    description(value: string): SillyGirlSchemaNode;
    default(value: any): SillyGirlSchemaNode;
    options(value: any[] | Record<string, any>): SillyGirlSchemaNode;
    required(value: string[] | boolean): SillyGirlSchemaNode;
    match(value: string | RegExp): SillyGirlSchemaNode;
    test(callback: (value: any, context: SillyGirlUserFormTestContext) => boolean | string | Promise<boolean | string>): SillyGirlSchemaNode;
    err(value: string): SillyGirlSchemaNode;
    format(value: string): SillyGirlSchemaNode;
    min(value: number): SillyGirlSchemaNode;
    max(value: number): SillyGirlSchemaNode;
    widget(value: string): SillyGirlSchemaNode;
    visible(condition: (form: Readonly<Record<string, any>>) => boolean): SillyGirlSchemaNode;
    toJSON(): Record<string, any>;
}
declare class SchemaNode implements SillyGirlSchemaNode {
    __schemaNode: boolean;
    schema: Record<string, any>;
    private lastRule;
    validators: Array<{
        runtime: string;
        source: string;
        message: string;
    }>;
    constructor(type: string, extra?: Record<string, any>);
    title(value: string): this;
    description(value: string): this;
    default(value: any): this;
    options(value: any[] | Record<string, any>): SchemaNode;
    required(value?: string[] | boolean): this;
    match(value: string | RegExp): this;
    test(callback: (value: any, context: SillyGirlUserFormTestContext) => boolean | string | Promise<boolean | string>): this;
    err(value: string): this;
    format(value: string): this;
    min(value: number): this;
    max(value: number): this;
    widget(value: string): this;
    visible(condition: (form: Readonly<Record<string, any>>) => boolean): this;
    toJSON(): Record<string, any>;
}
declare const formHelpers: {
    string: () => SchemaNode;
    number: () => SchemaNode;
    integer: () => SchemaNode;
    boolean: () => SchemaNode;
    array: (item?: any) => SchemaNode;
    object: (props?: Record<string, any>) => SchemaNode;
    select: (options: any[] | Record<string, any>) => SchemaNode;
};
declare class PluginConfigFormInstance {
    uuid: string;
    jsonSchema: Record<string, any>;
    userConfig: Record<string, any>;
    ready: Promise<Record<string, any>>;
    constructor(schema: any);
    init(): Promise<Record<string, any>>;
    get(): Promise<Record<string, any>>;
    set(values?: Record<string, any>): Promise<{
        error: string;
    }>;
}
interface FormFactory {
    (fields: Record<string, SillyGirlSchemaNode>): PluginConfigFormInstance;
    new (fields: Record<string, SillyGirlSchemaNode>): PluginConfigFormInstance;
    string: typeof formHelpers.string;
    number: typeof formHelpers.number;
    integer: typeof formHelpers.integer;
    boolean: typeof formHelpers.boolean;
    array: typeof formHelpers.array;
    object: typeof formHelpers.object;
    select: typeof formHelpers.select;
    defaults(fields: Record<string, SillyGirlSchemaNode>): any;
}
interface SillyGirlUserFormTestContext {
    values: Record<string, any>;
    user: {
        id: string;
        username: string;
        nickname: string;
        bindings: Record<string, any>;
    };
    plugin: {
        id: string;
        title: string;
    };
    config: Record<string, any>;
}
declare class UserFormInstance {
    definition: {
        schema: Record<string, any>;
        multiple: number;
        key_by: string[];
        validators: Record<string, any[]>;
    };
    constructor(fields: Record<string, SillyGirlSchemaNode>);
    multiple(limit: number): this;
    keyBy(fields: string[] | string): this;
    private register;
}
interface UserFormFactory extends FormFactory {
    (fields: Record<string, SillyGirlSchemaNode>): UserFormInstance;
    new (fields: Record<string, SillyGirlSchemaNode>): UserFormInstance;
}
declare const plugin: {
    Form: FormFactory;
};
declare const user: {
    Form: UserFormFactory;
    getUserList(options?: {
        withRecords?: boolean;
    }): Promise<SillyGirlUser[]>;
    getUser(selector: string | {
        id?: string;
        name?: string;
    }): Promise<SillyGirlUser | undefined>;
};
type ContainerKind = "smallcat" | "qinglong" | "daidai";
interface ContainerPanelInfo {
    index: number;
    id: string;
    name: string;
    address: string;
    status: string;
    message: string;
}
interface ContainerPanelList {
    type: ContainerKind;
    key: ContainerKind;
    label: string;
    total: number;
    list: ContainerPanelInfo[];
}
interface ContainerApi {
    QingLong: typeof QingLong;
    SmallCat: typeof SmallCat;
    DaiDai: typeof DaiDai;
    getList(kind?: ContainerKind | string): Promise<Record<ContainerKind, ContainerPanelList> | ContainerPanelList>;
    count(kind: ContainerKind | string): Promise<number>;
    get(kind: ContainerKind | string, id: number | string): Promise<ContainerPanelInfo | undefined>;
}
declare class QingLong {
    id: number;
    uuid: string;
    name: string;
    address: string;
    private panel;
    private token;
    private expiration;
    private ready;
    constructor(options: {
        id: number | string;
    });
    private init;
    private ensureToken;
    request(method: string, path: string, body?: any, query?: Record<string, any>): Promise<any>;
    getEnvs(options?: Record<string, any> | string): Promise<any>;
    getEnvById(id: number | string): Promise<any>;
    createEnv(env: any): Promise<any>;
    updateEnv(env: any): Promise<any>;
    deleteEnvs(ids: any): Promise<any>;
    moveEnv(id: number | string, arg1: any, arg2?: any): Promise<any>;
    disableEnvs(ids: any): Promise<any>;
    enableEnvs(ids: any): Promise<any>;
    updateEnvNames(arg1: any, arg2?: any): Promise<any>;
    systemNotify(title: string, content: string): Promise<any>;
}
declare class SmallCat {
    id: number;
    uuid: string;
    name: string;
    address: string;
    private panel;
    private ready;
    constructor(options: {
        id: number | string;
    });
    private init;
    request(method: string, path: string, body?: any, query?: Record<string, any>): Promise<any>;
    private post;
    createQr(type: any): Promise<any>;
    checkQr(uuid: string): Promise<any>;
    addUser(options: Record<string, any>): Promise<any>;
    rescanUser(options: Record<string, any>): Promise<any>;
    authorizedUsers(): Promise<any>;
    userList(): Promise<any>;
    checkUsers(options: Record<string, any>): Promise<any>;
    setUserRemark(options: Record<string, any>): Promise<any>;
    setUserDisabled(options: Record<string, any>): Promise<any>;
    deleteUser(options: Record<string, any>): Promise<any>;
    proxyList(): Promise<any>;
    testProxy(options: Record<string, any>): Promise<any>;
    addProxy(options: Record<string, any>): Promise<any>;
    deleteProxy(options: Record<string, any>): Promise<any>;
    creditBalance(): Promise<any>;
    creditLedger(query?: Record<string, any> | number): Promise<any>;
    getCode(options: {
        openid: string;
        appid: string;
    }): Promise<any>;
    getSession(options: {
        openid: string;
        appid: string;
    }): Promise<any>;
    refreshSession(options: {
        openid: string;
        appid: string;
    }): Promise<any>;
    getUserInfo(options: {
        openid: string;
        appid: string;
    }): Promise<any>;
    getEncryptKey(options: {
        openid: string;
        appid: string;
    }): Promise<any>;
    getPhoneNumber(options: {
        openid: string;
        appid: string;
    }): Promise<any>;
    cloud(options: Record<string, any>): Promise<any>;
    gateway(options: Record<string, any>): Promise<any>;
    qrCodeAuth(options: Record<string, any>): Promise<any>;
    oauth(options: Record<string, any>): Promise<any>;
    translateLink(options: Record<string, any>): Promise<any>;
    autoAuth(options: Record<string, any>): Promise<any>;
    appMsgExt(options: Record<string, any>): Promise<any>;
    appMsgLike(options: Record<string, any>): Promise<any>;
}
declare class DaiDai {
    id: number;
    uuid: string;
    name: string;
    address: string;
    private panel;
    private token;
    private expiration;
    private ready;
    constructor(options: {
        id: number | string;
    });
    private init;
    private ensureToken;
    request(method: string, path: string, body?: any, query?: Record<string, any>): Promise<any>;
    getEnvs(options?: Record<string, any> | string): Promise<any>;
    getEnvById(id: number | string): Promise<any>;
    createEnv(env: any): Promise<any>;
    updateEnv(env: any): Promise<any>;
    deleteEnv(id: number | string): Promise<any>;
    deleteEnvs(ids: any): Promise<any>;
    enableEnv(id: number | string): Promise<any>;
    disableEnv(id: number | string): Promise<any>;
    enableEnvs(ids: any): Promise<any>;
    disableEnvs(ids: any): Promise<any>;
    getTasks(options?: Record<string, any> | string): Promise<any>;
    getTaskById(id: number | string): Promise<any>;
    createTask(task: any): Promise<any>;
    updateTask(task: any): Promise<any>;
    deleteTask(id: number | string): Promise<any>;
    runTask(id: number | string): Promise<any>;
    stopTask(id: number | string): Promise<any>;
    enableTask(id: number | string): Promise<any>;
    disableTask(id: number | string): Promise<any>;
    systemNotify(title: string, content: string): Promise<any>;
}
interface StorageModifier {
    echo?: string;
    now?: any;
    message?: string;
    error?: string;
}
interface Message {
    message_id?: string;
    user_id: string;
    chat_id?: string;
    content: string;
    user_name?: string;
    chat_name?: string;
}
interface PushAdminOptions {
    platform?: string | string[];
    platforms?: string[];
    botId?: string;
    bot_id?: string;
    userIds?: string[];
    users?: string[];
}
declare class Adapter {
    platform: string;
    bot_id: string;
    call: any;
    constructor(options: {
        platform: string;
        bot_id: string;
        replyHandler?: (message: Message) => Promise<string | undefined>;
        actionHandler?: (message: Message) => Promise<string | undefined>;
    });
    receive(message: Message): Promise<undefined>;
    push(message: Message): Promise<string>;
    destroy(): Promise<void>;
    sender(options: any): Promise<Sender>;
}
declare let sender: Sender;
declare function sleep(ms?: number): Promise<unknown>;
interface UpdateOptions {
    releaseRepo?: string;
    releaseTag?: string;
    releaseAsset?: string;
    executablePath?: string;
    timeout?: number;
    restart?: boolean;
}
interface UpdateResult {
    mode?: string;
    repo: string;
    before: string;
    after: string;
    changed: boolean;
    output: string;
    restarted: boolean;
}
interface VersionInfo {
    current: string;
    remote: string;
    source: string;
    repository: string;
}
declare function restart(): Promise<{
    message?: string;
    changed?: boolean;
}>;
declare function version(): Promise<VersionInfo>;
declare function update(options?: UpdateOptions): Promise<UpdateResult>;
interface CQItem {
    type: string;
    params: Record<string, string>;
}
interface CQParams {
    [key: string]: string | number | boolean;
}
declare let utils: {
    sleep: typeof sleep;
    version: typeof version;
    restart: typeof restart;
    update: typeof update;
    buildCQTag: (type: string, params: CQParams, prefix?: string) => string;
    parseCQText: (text: string, prefix?: string) => (string | CQItem)[];
    image: (url: string) => string;
    video: (url: string) => string;
};
declare let console: {
    log(...args: any[]): void;
    info(...args: any[]): void;
    error(...args: any[]): void;
    debug(...args: any[]): void;
};
declare const container: ContainerApi;
export { Adapter, Bucket, container, plugin, user, sender, utils, console, };
