# ListVersionAliases

获取函数版本别名列表。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/aliases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
```

## 请求示例

```bash
hcloud FunctionGraph ListVersionAliases --cli-profile=profileName --project_id=value --function_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].name
    string    要获取的别名名称。
  [N].version
    string    别名对应的版本名称。
  [N].description
    string    别名描述信息。
  [N].last_modified
    string    别名最后修改时间。
  [N].alias_urn
    string    版本别名唯一标识。
  [N].additional_version_weights.{*}
    integer    灰度版本信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "additional_version_weights": {
      "v1": 10
    },
    "alias_urn": "urn:fss:{region}:46b6f338fc3445b8846c71dfb1fbxxxx:function:default:xxxxx:!a1",
    "description": "",
    "last_modified": "2019-10-31T11:37:58+08:00",
    "name": "a1",
    "version": "latest"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
