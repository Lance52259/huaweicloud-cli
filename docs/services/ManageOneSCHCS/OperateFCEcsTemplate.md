# OperateFCEcsTemplate

镜像操作，包含镜像转换为弹性云服务器，弹性云服务器转换为镜像。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/orchestration/v3.0/fcecs/templates/action`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --region
    required    string    header    区域ID。
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    required    string    body    云资源池ID。
  --is_template
    required    boolean    body    镜像操作类型(为false指镜像转为弹性云服务器，为true指弹性云服务器转为镜像)。
  --template_id
    required    string    body    镜像ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS OperateFCEcsTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS OperateFCEcsTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "is_template": true,
    "template_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS OperateFCEcsTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "ac350cc7-523f-4119-8c97-b1e73fc98ee5"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
