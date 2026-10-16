# ListDedicatedHostTags

查询所有专属主机的标签信息。

标签管理服务（TMS）使用该接口查询所有专属主机的标签数据。

- 云服务：DeH（DeH）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/dedicated-host-tags/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DeH ListDedicatedHostTags --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    标签键。
  tags.[N].values.[N]
    array<string>    标签值列表"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key-test",
      "value": "value-test"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
