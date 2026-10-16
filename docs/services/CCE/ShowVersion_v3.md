# ShowVersion

该API用于查询CCE服务当前支持的API版本信息列表。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CCE ShowVersion/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].id
    string    **参数解释：**
    API版本ID，例如v3。
    **约束限制：**
    由服务端配置指定，用户不可修改
    **取值范围：**
    - v3
    - v3.1
    
    **默认取值：**
    不涉及
  versions.[N].links.[N].href
    string    **参数解释：**
    API版本信息的链接。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  versions.[N].links.[N].rel
    string    **参数解释：**
    链接属性。
    **约束限制：**
    不涉及
    **取值范围：**
    - self：自助链接包含版本链接的资源。立即链接后使用这些链接。
    
    **默认取值：**
    不涉及
  versions.[N].min_version
    string    **参数解释：**
    如果API的这个版本支持微版本，则支持最小的微版本。如果不支持微版本，这将是空字符串。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  versions.[N].status
    string    **参数解释：**
    API版本的状态。
    **约束限制：**
    不涉及
    **取值范围：**
    - CURRENT：这是使用的API的首选版本
    - SUPPORTED：这是一个较老的，但仍然支持的API版本
    - DEPRECATED：一个被废弃的API版本，该版本将被删除
    
    **默认取值：**
    不涉及
  versions.[N].updated
    string    **参数解释：**
    API发布时间（UTC格式）。例如API版本为v3时，值为'2018-09-15 00:00:00Z'。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  versions.[N].version
    string    **参数解释：**
    如果API的这个版本支持微版本，则支持最大的微版本。如果不支持微版本，这将是空字符串。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
    {
      "id": "v3",
      "links": [
        {
          "href": "https://cce.region.***.com/v3",
          "rel": "self"
        }
      ],
      "min_version": "",
      "status": "CURRENT",
      "updated": "2018-09-15 00:00:00Z",
      "version": ""
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
