# CreatePreheatingTasks

创建预热任务。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/content/preheating-tasks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示在当前企业项目下添加缓存预热任务，"all"代表所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --preheating_task
    required    string    body    缓存预热设置。
  --preheating_task.urls.[N]
    required    array<string>    body    需要预热的URL必须带有“http://”或“https://”，多个URL用逗号分隔（"url1", "url2"），目前不支持对目录的预热，单个url的长度限制为4096字符,单次最多输入1000个url。
  --preheating_task.zh_url_encode
    optional    boolean    body    是否对url中的中文字符进行编码后预热，false代表不开启，true代表开启，开启后仅预热转码后的URL。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN CreatePreheatingTasks/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN CreatePreheatingTasks/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "preheating_task": {
      "urls": [
        {}
      ],
      "zh_url_encode": false
    }
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN CreatePreheatingTasks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  preheating_task
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "preheating_task": "7620242"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
