# CreatePreheatingTasks

创建预热任务。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`POST /v1.0/cdn/content/preheating-tasks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示在当前企业项目下添加缓存预热任务，"all"代表所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --preheating_task.urls.[N]
    required    array<string>    body    需要预热的URL必须带有“http://”或“https://”，多个URL用逗号分隔，目前不支持对目录的预热，单个url的长度限制为4096字符,单次最多输入1000个url。
  --preheating_task.zh_url_encode
    optional    boolean    body    是否对url中的中文字符进行编码后预热，false代表不开启，true代表开启，开启后仅预热转码后的URL。
```

## 请求示例

1. 执行 `hcloud CDN CreatePreheatingTasks/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN CreatePreheatingTasks/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "preheating_task": {
      "urls": [
        {}
      ],
      "zh_url_encode": true
    }
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud CDN CreatePreheatingTasks/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
  "preheating_task": "7620240"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
