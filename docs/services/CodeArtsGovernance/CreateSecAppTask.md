# CreateSecAppTask

创建移动应用安全任务并启动

- 云服务：CodeArtsGovernance（CodeArtsGovernance）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/secapp/task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file
    required    file    formData    待扫描文件，后缀为.apk或.hap,专业版大小限制为2G，免费版大小限制为100M
  --version
    required    integer    formData    版本：0免费版，1专业版
  --personal_info_share_url
    optional    string    formData    个人信息第三方共享目录URL
  --privacy_statement_url
    optional    string    formData    隐私申明URL
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsGovernance CreateSecAppTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsGovernance CreateSecAppTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "formData": {
    "file": "path/to/file",
    "personal_info_share_url": "value",
    "privacy_statement_url": "value",
    "version": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsGovernance CreateSecAppTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  info_code
    string    状态码:
      * success - 成功
      * failure - 失败
  info_description
    string    返回的提示信息
  task_id
    string    任务ID
  task_status
    string    任务状态:
      * WAITING - 等待
      * RUNNING - 进行
      * SUCCESS - 完成
      * FAILURE - 失败
      * STOP - 停止
      * DELETED - 删除
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "info_code": "success",
  "info_description": "Operation succeeded",
  "task_id": "86fbaadb-32a8-4533-8927-e955520ce40e",
  "task_status": "WAITING"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
