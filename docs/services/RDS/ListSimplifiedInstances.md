# ListSimplifiedInstances

获取指定实例详情

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/simplified-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_ids.[N]
    required    array<string>    body    实例id集合
```

## 请求示例

1. 执行 `hcloud RDS ListSimplifiedInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListSimplifiedInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud RDS ListSimplifiedInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
