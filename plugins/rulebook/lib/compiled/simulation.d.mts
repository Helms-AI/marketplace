export type Mode = 'always' | 'manual' | 'on-demand' | 'glob';
export interface Rule {
    readonly slug: string;
    readonly sourcePath: string;
    readonly relPath: string;
    readonly originHub: string | null;
    readonly locked: boolean;
    readonly body: string;
    readonly frontmatter: {
        readonly mode: Mode;
        readonly paths?: readonly string[];
        readonly harnesses?: readonly string[];
        readonly description?: string;
    };
}
export interface Replacement {
    readonly overridden: string;
    readonly by: string;
    readonly reason: string;
}
export interface Plan {
    readonly rules: readonly Rule[];
    readonly overrides: readonly Replacement[];
    readonly errors: readonly string[];
    readonly enabled: readonly string[];
    readonly destinations: ReadonlyMap<string, readonly string[]>;
    readonly projections: ReadonlyMap<string, {
        readonly harness: string;
    }>;
}
export interface Scenario {
    readonly harness: string;
    readonly files: readonly string[];
    readonly task: string;
    readonly requested: readonly string[];
}
export type Relevance = 'included' | 'candidate' | 'excluded';
export interface Decision {
    readonly relevance: Relevance;
    readonly reason: string;
}
export interface DecisionRow extends Decision {
    readonly id: string;
    readonly source: string;
    readonly origin: string | null;
    readonly locked: boolean;
    readonly mode: Mode;
    readonly destinations: readonly string[];
    readonly bodyBytes: number;
}
export interface Simulation {
    readonly ok: boolean;
    readonly harness: string;
    readonly errors: readonly string[];
    readonly rules: readonly DecisionRow[];
    readonly overrides: readonly Replacement[];
    readonly includedBodyBytes: number;
    readonly estimatedBodyTokens: number;
}
export interface Matcher<T> {
    matches(value: T, pattern: string): boolean;
}
export type Applicability<T> = (subject: T, input: Scenario) => Decision;
export type Strategies = Readonly<Record<Mode, Applicability<Rule>>>;
export declare function createStrategies(glob?: Matcher<string>): Strategies;
export declare function simulate(plan: Plan, input: Scenario, strategies?: Strategies): Simulation;
export interface ImpactFilter {
    readonly hub: string;
    readonly rule?: string;
}
export interface ImpactRow {
    readonly source: string;
    readonly id: string;
    readonly replacedBy: string | null;
    readonly projections: readonly string[];
    readonly harnesses: readonly string[];
    readonly bodyBytes: number;
}
export interface WorkspaceImpact {
    readonly workspace: string;
    readonly rules: readonly ImpactRow[];
    readonly errors: readonly string[];
}
export interface WorkspacePlan extends Plan {
    readonly inventory: readonly Pick<Rule, 'slug' | 'sourcePath' | 'relPath' | 'body'>[];
}
export interface ImpactReport {
    readonly ok: boolean;
    readonly scope: 'local snapshots';
    readonly scanned: number;
    readonly workspaces: readonly WorkspaceImpact[];
}
export type SnapshotReader = (workspace: string) => WorkspacePlan;
export declare function assessImpact(filter: ImpactFilter, roots: readonly string[], read: SnapshotReader): ImpactReport;
