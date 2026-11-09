# UpdateAgencyMapping

更新用户（组）与IAM委托之间的映射关系。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/clusters/{{cluster_id}}/agency-mapping`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud MRS UpdateAgencyMapping/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS UpdateAgencyMapping/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_mappings": [
      {
        "agency": "agency01",
        "agency_id": "092adc623c00d2ea4fdac01d4b637f0b",
        "identifier_type": "User",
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MRS UpdateAgencyMapping/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
