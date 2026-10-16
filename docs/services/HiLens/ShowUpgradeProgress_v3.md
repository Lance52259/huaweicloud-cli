# ShowUpgradeProgress

获取设备固件升级进度。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/node-manager/node/{{node_id}}/firmware/upgrade-progress`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --node_id
    required    string    path    设备ID，从专业版HiLens控制台设备管理[查询设备列表](ListNodeUsingGeT.xml)获取
  --limit
    optional    integer    query    每页显示的条目数量，取值范围1~100，默认为100
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
```

## 请求示例

```bash
hcloud HiLens ShowUpgradeProgress/v3 --cli-profile=profileName --project_id=value --node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version
    string    升级的固件版本
  status
    integer    固件升级状态，1:升级中 2:升级失败 3:升级成功
  progress
    string    固件升级进度，用数字0-100表示
  cause
    string    固件升级失败原因
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cause": "string",
  "progress": "string",
  "status": "string",
  "version": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
