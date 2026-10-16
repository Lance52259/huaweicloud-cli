# CreateSharedTag

指定共享添加一个标签。
一个共享上最多有20个标签。
一个共享上的多个标签的key不允许重复。
此接口为幂等接口：如果要添加的key在共享上已存在，则覆盖更新标签。


- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sfs-turbo/{{share_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    共享ID
  --tag.key
    required    string    body    标签的键。
    
    最大长度128个字符。 
    
    key不能为空，不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。只能包含大写字母、小写字母、数字，特殊字符"-"和"_"。
  --tag.value
    required    string    body    标签的值。
    
    每个值最大长度255个字符，可以为空字符串。
    
    不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。只能包含大写字母、小写字母、数字，特殊字符"-"和"_"。
```

## 请求示例

```bash
hcloud SFSTurbo CreateSharedTag --cli-profile=profileName --project_id=value --share_id=value --tag.key=value --tag.value=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
