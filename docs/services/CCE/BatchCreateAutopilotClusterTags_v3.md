# BatchCreateAutopilotClusterTags

该API用于批量添加指定集群的资源标签。
> - 每个集群支持最多20个资源标签。
> - 此接口为幂等接口：创建时，如果创建的标签已经存在（key/value均相同视为重复），默认处理成功；key相同，value不同时会覆盖原有标签。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/tags/create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --tags.[N].key
    optional    string    body    **参数解释：**
    Key值。
    **约束限制：**
    不涉及
    **取值范围：**
    - 不能为空且首尾不能包含空格，最多支持128个字符
    - 可用UTF-8格式表示的任意语种字母、数字和空格
    - 支持部分特殊字符：_.:=+-@
    - 不能以"\_sys\_"开头
    
    **默认取值：**
    不涉及
  --tags.[N].value
    optional    string    body    Value值。
    - 可以为空但不能缺省，最多支持255个字符
    - 可用UTF-8格式表示的汉字、字母、数字和空格
    - 支持部分特殊字符：_.:/=+-@
```

## 请求示例

```bash
hcloud CCE BatchCreateAutopilotClusterTags/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
