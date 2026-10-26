# ListCaptureResult

获取抓包任务结果

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/capture-task/capture-result`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --task_id
    required    string    query    抓包任务id，可通过[查询抓包任务接口](ListCaptureTask.xml)查询获得，通过返回值中的data.records.task_id（.表示各对象之间层级的区分）获得。
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --ip
    optional    array<string>    query    指定公网ip
  --type
    optional    integer    query    是否指定公网ip下载，0：无限制，1：指定公网ip下载
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW ListCaptureResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListCaptureResult --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "ip": [
      "value1"
    ],
    "task_id": "value",
    "type": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CFW ListCaptureResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.captcha
    string    下载链接提取码，用于打开下载链接时使用。
  data.expires
    integer    下载链接过期时间
  data.file_list.[N].file_name
    string    文件名称
  data.file_list.[N].url
    string    下载链接
  data.file_list.[N].file_path
    string    文件路径
  data.request_header.Host
    string    主机
  data.url
    string    下载链接
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "captcha": "696821",
    "expires": 30,
    "url": "testurl"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
