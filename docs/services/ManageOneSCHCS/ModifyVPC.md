# ModifyVPC

修改VPC，包括名称和描述。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/orchestration/v3.0/fcvpc/vpcs/{{vpc_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --region
    required    string    header    地域。
  --X-Language
    optional    string    header    语言信息。
  --vpc_id
    required    string    path    VPC ID。
  --cloud_infra_id
    required    string    body    云资源池ID。
  --description
    optional    string    body    修改后的VPC描述，长度范围是0-1024个字符。不能包含<和>。
  --name
    optional    string    body    修改后的VPC名称，名称为中文字符、英文字符、数字、中划线、下划线组成，长度范围是1-64个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ModifyVPC --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyVPC --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "description": "value",
    "name": "value"
  },
  "path": {
    "vpc_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ModifyVPC --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
