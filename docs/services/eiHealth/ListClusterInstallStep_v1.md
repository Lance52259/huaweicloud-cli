# ListClusterInstallStep

查询指定集群安装步骤列表。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/system/computing-clusters/{{cluster_id}}/steps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    计算集群ID。
```

## 请求示例

```bash
hcloud eiHealth ListClusterInstallStep/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  installs.[N].name
    string    安装步骤。
  installs.[N].status
    string    -
  installs.[N].failed_reason
    string    失败原因。
  uninstalls.[N].name
    string    安装步骤。
  uninstalls.[N].status
    string    -
  uninstalls.[N].failed_reason
    string    失败原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "installs": [
    {
      "failed_reason": "internal error.",
      "name": "elb install",
      "status": "FAILED"
    }
  ],
  "uninstalls": [
    {
      "name": "vpcep install",
      "status": "FINISHED"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
