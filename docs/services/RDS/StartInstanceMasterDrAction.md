# StartInstanceMasterDrAction

建立跨云容灾关系时配置主实例的容灾能力。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST 05 /v3/{{project_id}}/instances/{{instance_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID。
  --build_master_dr_relation.target_instance_id
    required    string    body    灾备实例的实例ID。
  --build_master_dr_relation.target_ip
    required    string    body    灾备实例的数据虚拟IP（数据VIP）。
  --build_master_dr_relation.target_project_id
    required    string    body    灾备实例所在租户的项目 ID。
  --build_master_dr_relation.target_region
    required    string    body    灾备实例所在的区域 ID。
  --build_master_dr_relation.target_subnet
    required    string    body    灾备实例的子网地址。
```

## 请求示例

1. 执行 `hcloud RDS StartInstanceMasterDrAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS StartInstanceMasterDrAction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "build_master_dr_relation": {
      "target_instance_id": "value",
      "target_ip": "value",
      "target_project_id": "value",
      "target_region": "value",
      "target_subnet": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS StartInstanceMasterDrAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
