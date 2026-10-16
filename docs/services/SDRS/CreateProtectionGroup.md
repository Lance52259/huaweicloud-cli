# CreateProtectionGroup

创建保护组。
说明：
本接口为异步接口，调用成功只是表示请求下发，创建结果需要通过“查询job状态”接口获取

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/server-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_group.domain_id
    required    string    body    指定双活域的ID。
  --server_group.name
    required    string    body    指定保护组的名称，最大支持长度为64个字节。只包含中文字符、英文字母（a～ｚ、Ａ～Ｚ）、数字（０~９）、小数点（．）、下划线（_）、中划线（-）。
  --server_group.source_availability_zone
    required    string    body    指定保护组的生产站点可用区名称。
  --server_group.source_vpc_id
    required    string    body    生产站点虚拟私有云ID。
  --server_group.target_availability_zone
    required    string    body    指定保护组的容灾站点可用区名称。
  --server_group.description
    optional    string    body    指定保护组的描述，最大支持长度为64个字节。不能包含左尖括号（<）或右尖括号（>）。
  --server_group.dr_type
    optional    string    body    部署模式。默认值为“migration”，migration表示VPC内迁移。
```

## 请求示例

1. 执行 `hcloud SDRS CreateProtectionGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS CreateProtectionGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "server_group": {
      "description": "value",
      "domain_id": "value",
      "dr_type": "value",
      "name": "value",
      "source_availability_zone": "value",
      "source_vpc_id": "value",
      "target_availability_zone": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SDRS CreateProtectionGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    成功返回jobId信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "0000000062db92d70162db9d200f000a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
