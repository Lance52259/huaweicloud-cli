# ShowApiInfo

查询指定版本号的云解析服务API版本信息。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /{{version}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --version
    required    string    path    **参数解释：**
    待查询版本号。
    **约束限制：**
    不涉及。
    **取值范围：**
    v2。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud DNS ShowApiInfo --cli-profile=profileName --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version.id
    string    **参数解释：**
    版本号。
    **取值范围：**
    v2。
  version.status
    string    **参数解释：**
    版本状态。
    **取值范围：**
    - CURRENT：表示该版本为主推版本。
    - SUPPORTED：表示为老版本，但是现在还继续支持。
    - DEPRECATED：表示为废弃版本，存在后续删除的可能。
  version.links.[N].href
    string    **参数解释：**
    对应快捷链接。
    **取值范围：**
    不涉及。
  version.links.[N].rel
    string    **参数解释：**
    快捷链接标记名称。
    **取值范围：**
    不涉及。
  version.updated
    string    **参数解释：**
    版本发布时间。
    **取值范围：**
    不涉及。
  version.version
    string    **参数解释：**
    支持的最大微版本号。
    **取值范围：**
    若该版本API不支持微版本，则为空。
  version.min_version
    string    **参数解释：**
    支持的最小微版本号。
    **取值范围：**
    若该版本API不支持微版本，则为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "version": {
    "id": "v2",
    "links": [
      {
        "href": "https://Endpoint/v2/",
        "rel": "self"
      }
    ],
    "min_version": "",
    "status": "CURRENT",
    "updated": "2018-09-18T00:00:00Z",
    "version": ""
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
