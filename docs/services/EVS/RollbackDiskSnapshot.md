# RollbackDiskSnapshot

将快照数据回滚到云硬盘。该接口已废弃，请使用性能更佳的接口。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/os-vendor-snapshots/{{snapshot_id}}/rollback`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot_id
    required    string    path    快照ID。
  --rollback.name
    optional    string    body    回滚的目标云硬盘的ID。
    
    查询目标磁盘的ID，请参见[查询单个云硬盘快照详细信息](https://support.huaweicloud.com/api-evs/evs_04_2019.html) 中的响应“volume_id”。
  --rollback.volume_id
    optional    string    body    回滚的目标云硬盘名称。最大支持255个字节。
    
    查询目标磁盘的名称，请参见[查询单个云硬盘详情](https://support.huaweicloud.com/api-evs/evs_04_3005.html) 中的响应“name”。
    
    >说明：
    >name不能单独传，若传name，必须带上对应的volume_id。
```

## 请求示例

```bash
hcloud EVS RollbackDiskSnapshot --cli-profile=profileName --project_id=value --snapshot_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  rollback.volume_id
    string    快照回滚的目标云硬盘的ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "rollback": {
    "volume_id": "5aa119a8-d25b-45a7-8d1b-88e127885635"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
