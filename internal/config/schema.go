package config
import "gopkg.in/yaml.v3"

type Parameter struct {
 Type *string `yaml:"type,omitempty"`
 Label *string `yaml:"label,omitempty"`
 Description *string `yaml:"description,omitempty"`
 Default *string `yaml:"default,omitempty"`
 Min *string `yaml:"min,omitempty"`
 Max *string `yaml:"max,omitempty"`
 Source *string `yaml:"source,omitempty"`
 Flag *string `yaml:"flag,omitempty"`
 Required *bool `yaml:"required,omitempty"`
 Options *[]string `yaml:"options,omitempty"`
}
type Recipe struct {
 Group *string `yaml:"group,omitempty"`
 Label *string `yaml:"label,omitempty"`
 Description *string `yaml:"description,omitempty"`
 Icon *string `yaml:"icon,omitempty"`
 Confirm *bool `yaml:"confirm,omitempty"`
 Hidden *bool `yaml:"hidden,omitempty"`
 Parameters map[string]Parameter `yaml:"parameters,omitempty"`
}
type Group struct {
 Icon string `yaml:"icon,omitempty"`
 Order int `yaml:"order,omitempty"`
}
type Window struct {
 Width int `yaml:"width,omitempty"`
 Height int `yaml:"height,omitempty"`
}
type Sidebar struct {
 Collapsible *bool `yaml:"collapsible,omitempty"`
 ExpandFirstGroup *bool `yaml:"expand_first_group,omitempty"`
 ShowIcons *bool `yaml:"show_icons,omitempty"`
}
type Execution struct {
 ShowCommand *bool `yaml:"show_command,omitempty"`
 ShowDuration *bool `yaml:"show_duration,omitempty"`
 ShowSpinner *bool `yaml:"show_spinner,omitempty"`
}
type Output struct {
 AutoScroll *bool `yaml:"auto_scroll,omitempty"`
 ClearBeforeRun *bool `yaml:"clear_before_run,omitempty"`
}
type Settings struct {
 Title string `yaml:"title,omitempty"`
 Description string `yaml:"description,omitempty"`
 Theme string `yaml:"theme,omitempty"`
 Window Window `yaml:"window,omitempty"`
 Sidebar Sidebar `yaml:"sidebar,omitempty"`
 Execution Execution `yaml:"execution,omitempty"`
 Output Output `yaml:"output,omitempty"`
}
type Config struct {
 Version int `yaml:"version"`
 Studio Settings `yaml:"studio,omitempty"`
 Groups map[string]Group `yaml:"groups,omitempty"`
 Defaults Recipe `yaml:"defaults,omitempty"`
 Patterns map[string]Recipe `yaml:"patterns,omitempty"`
 Recipes map[string]Recipe `yaml:"recipes,omitempty"`
 Catalog map[string]yaml.Node `yaml:",inline"`
}
func Enabled(p *bool, fallback bool)bool {if p==nil{return fallback};return *p}
