# ListInstallation

查询安装脚本列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/nodes/installation-scripts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ListInstallation/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    计数
  records.[N].commands
    string    方法
  records.[N].os_type
    string    操作系统类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "records": [
    {
      "commands": "curl -k -o /opt/cloud/isap-agent.tar.gz --create-dirs https://secxxer.xxx.xxx.com/v1/09xxxx0527/workspaces/ffxxxc28b/collector/files/isap-agent.tar.gz \u0026\u0026 tar -xzvf /oxxx/isap-agent.tar.gz -C /oxxx \u0026\u0026 sh /oxxx/isxxxnt.sh 09xxxx527 ff867xxxxc28b https://sxxter.xxx.xxx.com https://ixx.xxx.xxx.com/v3/auth/tokens",
      "os_type": "Euler"
    },
    {
      "commands": "curl -k -o /opt/cloud/isap-agent.tar.gz --create-dirs https://secxxxter.xxx.xxx.com/v1/09xxx527/workspaces/ff8xxx8b/collector/files/isxxxnt.tar.gz \u0026\u0026 tar -xzvf /oxxx/isaxxxent.tar.gz -C /oxxx \u0026\u0026 sh /oxxx/isxnt.sh 099xxxx27 ff86xxxx8b https://sexxxter.xxx.xxx.com https://ixm.xxx.xxx.com/v3/auth/tokens",
      "os_type": "CentOS"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
