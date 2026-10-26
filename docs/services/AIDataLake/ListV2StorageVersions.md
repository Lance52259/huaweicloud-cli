# ListV2StorageVersions

查询存储资源操作记录列表。此接口为同步接口。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/storages/versions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：**参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。 
    **取值范围**：长度为32-36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：1~100。
    **默认取值**：10。
  --name
    optional    string    query    **参数解释**：存储资源名称。
    **约束限制**：长度为1~63。
    **取值范围**：长度为1~63个字符，遵循RFC 1035规范，支持小写字母、数字、中划线，必须字母开头、字母或数字结尾。
    **默认取值**：不涉及。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：0~1000000000。
    **默认取值**：0。
  --operation_result
    optional    string    query    **参数解释**：操作结果，不传则查询所有状态的操作记录。
    **约束限制**：不涉及。
    **取值范围**：
      - SUCCESS：操作成功。
      - EXECUTING：执行中。
      - FAILED：操作失败。
    **默认取值**：不涉及。
  --storage_id
    optional    string    query    **参数解释**：存储资源ID，可通过[查询存储资源列表](ListV2Storages.xml)获取存储资源ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~64的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --type
    optional    string    query    **参数解释**：存储资源类型。
    **约束限制**：不涉及。
    **取值范围**：
      - File：文件存储。
      - Cache：缓存存储。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListV2StorageVersions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListV2StorageVersions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "operation_result": "value",
    "storage_id": "value",
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListV2StorageVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
