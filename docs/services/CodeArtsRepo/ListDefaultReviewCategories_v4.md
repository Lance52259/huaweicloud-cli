# ListDefaultReviewCategories

获取默认的检视意见分类

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/default-review-categories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CodeArtsRepo ListDefaultReviewCategories/v4 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "codehub_default_categories": [
    {
      "key": "realize",
      "name_en": "Realize",
      "name_zh": "算法实现",
      "sub_categories": null
    }
  ],
  "hicode_default_categories": [
    {
      "key": "code_style",
      "name_en": "Code Style",
      "name_zh": "编程规范(代码级)",
      "sub_categories": [
        {
          "key": "code_format_or_name",
          "name_en": "Code format/Name",
          "name_zh": "排版/命名",
          "sub_categories": null
        }
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
