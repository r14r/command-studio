export type Choice={value:string;label:string}
export type Param={name:string;label:string;description:string;type:string;default:string;required:boolean;options:string[]|null;choices?:Choice[];provider?:string}
export type Target={id:string;label:string;description:string;group:string;application?:string;parameters:Param[]|null;parallel?:boolean;parameter_usage?:Record<string,string[]>;steps?:{id:string;label:string;command:string;depends_on?:string[]|null}[]}
export type Run={id:string;target:string;workflow:boolean;status:string;output:string;error?:string;steps:{id:string;status:string;attempts:number;duration:number;error?:string;progress?:{current:number;total:number;message:string}}[]}
