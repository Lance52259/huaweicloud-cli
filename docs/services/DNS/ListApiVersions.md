# ListApiVersions

查询云解析服务支持的所有API版本信息列表。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud DNS ListApiVersions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.values.[N].status
    string    **参数解释：**
    版本状态。
    **取值范围：**
    - CURRENT：表示该版本为主推版本。
    - SUPPORTED：表示为老版本，但是现在还在继续支持。
    - DEPRECATED：表示为废弃版本，存在后续删除的可能。
  versions.values.[N].id
    string    **参数解释：**
    版本号。
    **取值范围：**
    v2。
  versions.values.[N].links.[N].href
    string    **参数解释：**
    对应快捷链接。
    **取值范围：**
    不涉及。
  versions.values.[N].links.[N].rel
    string    **参数解释：**
    快捷链接标记名称。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": {
    "values": [
      {
        "id": "v2",
        "links": [
          {
            "href": "https://Endpoint/v2",
            "rel": "self"
          }
        ],
        "status": "CURRENT"
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
