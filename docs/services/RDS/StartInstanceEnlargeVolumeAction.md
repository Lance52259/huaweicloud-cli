# StartInstanceEnlargeVolumeAction

扩容数据库实例的磁盘空间。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST 02 /v3/{{project_id}}/instances/{{instance_id}}/action`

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
  --enlarge_volume.size
    required    integer    body    每次扩容最小容量为10GB，实例所选容量大小必须为10的整数倍，取值范围：40GB~4000GB。
    - MySQL部分用户支持11GB~10000GB，如果您想开通该功能，请联系客服。
    - PostgreSQL部分用户支持40GB~15000GB，如果您想开通该功能，请联系客服。
  --enlarge_volume.is_auto_pay
    optional    boolean    body    变更包周期实例的规格时可指定，表示是否自动从客户的账户中支付。
    - true，为自动支付。
    - false，为手动支付，默认该方式。
```

## 请求示例

1. 执行 `hcloud RDS StartInstanceEnlargeVolumeAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS StartInstanceEnlargeVolumeAction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enlarge_volume": {
      "is_auto_pay": true,
      "size": 1
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS StartInstanceEnlargeVolumeAction --cli-profile=profileName --cli-jsonInput=request.json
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
