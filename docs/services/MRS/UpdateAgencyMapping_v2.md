# UpdateAgencyMapping

更新用户（组）与IAM委托之间的映射关系。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/clusters/{{cluster_id}}/agency-mapping`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。获取方法，请参见[获取集群ID](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)。
  --agency_mappings.[N].agency
    required    string    body    该映射绑定的IAM委托名称。
  --agency_mappings.[N].agency_id
    required    string    body    该映射关系绑定的委托的的唯一标识码。请前往IAM，单击“委托”按钮，进入委托页面，将鼠标放置委托名称上，在弹窗中获取委托唯一标识码。
  --agency_mappings.[N].identifier_type
    required    string    body    委托类型，分为“User”和“Group”两种。
    - User表示该映射关系为针对用户的映射，identifiers中填写用户名称列表。
    - Group表示该映射关系为针对用户组的映射，identifiers中填写用户组名称列表。
  --agency_mappings.[N].identifiers.[N]
    required    array<string>    body    IAM委托映射的用户（组）名称列表。请前往IAM，单击“用户（组）”按钮，获取用户（组）名称列表。
```

## 请求示例

1. 执行 `hcloud MRS UpdateAgencyMapping/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS UpdateAgencyMapping/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_mappings": [
      {
        "agency": "value",
        "agency_id": "value",
        "identifier_type": "value",
        "identifiers": [
          {}
        ]
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MRS UpdateAgencyMapping/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    更新映射请求操作结果，succeeded为操作成功，failed为操作失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "succeeded"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
