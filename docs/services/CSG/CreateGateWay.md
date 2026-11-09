# CreateGateWay

创建云储存网关。
- 一个云储存网关关联一个线下具体的网关。

- 云服务：CSG（CSG）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/gateway`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    云储存网关名称，最大支持长度为64个字节。只包含中文字符、英文字母（a-z、A-Z）、数字（0-9）、下划线（_）、中划线（-）
  --platform
    required    string    body    枚举，可取值为Physical
  --type
    required    string    body    云储存网关网关类型，枚举，可取值为FILE
  --version
    required    string    body    云储存网关版本，数字和点间隔的版本号，允许长度1-64
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSG CreateGateWay --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSG CreateGateWay --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "name": "string",
    "platform": "string",
    "type": "string",
    "version": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSG CreateGateWay --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  requestId
    string    requestId
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "myGateway",
  "platform": "Vmware ESXi6.0",
  "type": "FILE",
  "version": "en-us"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
