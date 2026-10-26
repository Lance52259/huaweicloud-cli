# CollectAllResourcesSummary

查询当前帐号的资源概览，需要当前用户有resourcecenter::listResourceSummary权限。

- 云服务：RC（RC）
- 接口版本：v1
- 请求方式：`GET /v1/resource-center/all-resources/summary`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --ep_id.[N]
    optional    array<string>    query    企业项目ID列表
  --name
    optional    string    query    资源名称
  --project_id.[N]
    optional    array<string>    query    项目ID
  --region_id.[N]
    optional    array<string>    query    区域ID列表
  --tags.[N]
    optional    array<string>    query    标签列表
  --type.[N]
    optional    array<string>    query    资源类型（provider.type）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RC CollectAllResourcesSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RC CollectAllResourcesSummary --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "ep_id.[N]": [
      "value1"
    ],
    "name": "value",
    "project_id.[N]": [
      "value1"
    ],
    "region_id.[N]": [
      "value1"
    ],
    "tags.[N]": [
      "value1"
    ],
    "type.[N]": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RC CollectAllResourcesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "provider": "obs",
    "types": [
      {
        "regions": [
          {
            "count": 5,
            "region_id": "regionid1"
          }
        ],
        "type": "buckets"
      }
    ]
  },
  {
    "provider": "ecs",
    "types": [
      {
        "regions": [
          {
            "count": 1,
            "region_id": "regionid2"
          }
        ],
        "type": "cloudservers"
      }
    ]
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
