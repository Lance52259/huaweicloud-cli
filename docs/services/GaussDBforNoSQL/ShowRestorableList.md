# ShowRestorableList

查询用户可恢复的实例列表

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/backups/{{backup_id}}/restorable-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup_id
    required    string    path    备份文件ID
  --limit
    optional    integer    query    查询个数上限值。取值范围：1~100。不传该参数时，默认查询前100条信息。
  --offset
    optional    integer    query    索引位置偏移量。取值大于或等于0。不传该参数时，查询偏移量默认为0。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ShowRestorableList --cli-profile=profileName --project_id=value --backup_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    可恢复的实例总数
  restorable_instances.[N].instance_id
    string    实例ID
  restorable_instances.[N].instance_mode
    string    实例模式
  restorable_instances.[N].engine_name
    string    引擎名称
  restorable_instances.[N].engine_version
    string    引擎版本
  restorable_instances.[N].vpc_id
    string    VPC ID。
  restorable_instances.[N].subnet_ids.[N]
    array<string>    子网ID列表
  restorable_instances.[N].security_group_ids.[N]
    array<string>    安全组ID列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "restorable_instances": [
    {
      "engine_name": "geminimongodb",
      "engine_version": "4.0.3.11",
      "instance_id": "6aef2786115341b6a18a67e0ee6ef664in10",
      "instance_mode": "ReplicaSet",
      "security_group_ids": [
        "7aa51dbf-5b63-40db-9724-dad3c4828b58"
      ],
      "subnet_ids": [
        "f1df08c5-71d1-406a-aff0-de435a51007"
      ],
      "vpc_id": "674e9b42-cd8d-4d25-a2e6-5abcc565b961"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
