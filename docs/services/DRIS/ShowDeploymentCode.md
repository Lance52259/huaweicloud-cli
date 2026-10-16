# ShowDeploymentCode

生成部署应用安装命令,然后在ITS800或者ATLAS500上通过Shell执行

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/v2x-edges/{{v2x_edge_id}}/deployment-code`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Domain-Id
    required    string    header    **参数说明**：租户ID，内部使用。
  --Instance-Id
    optional    string    header    "**参数说明**：实例ID。dris物理实例的唯一标识。获取方法参见[获取Instance-Id](https://support.huaweicloud.com/api-v2x/v2x_04_0030.html)。
    
    **取值范围**：仅支持数字，小写字母和横杠（-）的组合，长度36。"
  --v2x_edge_id
    required    string    path    **参数说明**：Edge ID，用于唯一标识一个Edge
```

## 请求示例

```bash
hcloud DRIS ShowDeploymentCode --cli-profile=profileName --project_id=value --X-Domain-Id=value --v2x_edge_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  cmd
    string    **参数说明**：生成的安装命令。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "cmd": "this is a cmd"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
