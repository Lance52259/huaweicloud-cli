# ListEnterpriseProjectCollect

查询企业项目收藏。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/enterprise-project-collect`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    **参数解释：**
    分页查询每页显示的条目数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义，在1~500范围。
    **默认取值：**
    不涉及。
  --id
    optional    string    query    **参数解释：**
    唯一标识id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --marker
    optional    string    query    **参数解释：**
    分页参数，上一页请求最后一个id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud COC ListEnterpriseProjectCollect --cli-profile=profileName --limit=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    string    **参数解释：**
    唯一标识id。
    **取值范围：**
    不涉及。
  data.[N].user_id
    string    **参数解释：**
    用户id。
    **取值范围：**
    不涉及。
  data.[N].ep_id_list.[N]
    array<string>    **参数解释：**
    企业项目收藏列表。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "ep_id_list": [
        "0",
        "a30b64a9-4b25-46b1-b063-ed477ee94069",
        "fae3f65d-43b1-4ec6-bd0f-ba23c3d1df05"
      ],
      "id": "67f377fb82f8e23d90f75574",
      "user_id": "653989085ba7487184d7cf219b8aa51e"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
