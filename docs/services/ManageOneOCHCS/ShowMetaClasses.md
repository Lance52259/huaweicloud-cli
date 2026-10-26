# ShowMetaClasses

分页查询CI类型。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/tenant-resource/v1/classes`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --pageNo
    optional    integer    query    页码，1对应第一页。
  --pageSize
    optional    integer    query    分页大小，与pageNo配合使用。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowMetaClasses --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currentPage": 1,
  "objList": [
    {
      "description": "BASE CLASS",
      "id": 1,
      "name": "BaseClass"
    },
    {
      "description": "FLOATING_IPS",
      "id": 1000,
      "name": "CLOUD_FLOATING_IPS",
      "parentName": "BaseClass"
    }
  ],
  "pageSize": 2,
  "totalNum": 56,
  "totalPageNo": 28
}
```

## 常见错误码

该云服务暂无内置错误码数据。
