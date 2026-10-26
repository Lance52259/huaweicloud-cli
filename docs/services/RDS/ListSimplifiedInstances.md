# ListSimplifiedInstances

获取指定实例详情

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/simplified-instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_ids.[N]
    required    array<string>    body    实例id集合
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListSimplifiedInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListSimplifiedInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListSimplifiedInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "availability_zone_ids": [
        "cn-southwest-244a",
        "cn-southwest-244a"
      ],
      "current_actions": [
        "SHUTDOWN_SERVER"
      ],
      "engine_name": "postgresql",
      "engine_version": "14.6.0",
      "enterprise_project_id": "0",
      "frozen": false,
      "id": "5f2eb282c0e14346acfde50f91e6cc96in03",
      "instance_status": "shutdown",
      "name": "rds-41b5",
      "pay_model": "0",
      "read_only_instances": [],
      "spec_code": "rds.pg.n1.large.2.ha",
      "type": "Ha",
      "volume_size": 80,
      "volume_type": "CLOUDSSD"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
