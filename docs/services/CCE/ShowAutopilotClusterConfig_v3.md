# ShowAutopilotClusterConfig

获取集群组件上报的LTS的配置信息

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /autopilot/v3/projects/{{project_id}}/cluster/{{cluster_id}}/log-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --type
    optional    string    query    **参数解释**：
    组件类型，不填写则查询全部类型。
    
    **约束限制**：
    合法取值为control，audit，system-addon
    
    **取值范围**：
    - control: 控制面组件日志。
    - audit: 控制面审计日志。
    - system-addon: 系统插件日志。
    
    **默认取值**：
    无
```

## 请求示例

```bash
hcloud CCE ShowAutopilotClusterConfig/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ttl_in_days
    integer    存储时长
  log_configs.[N].name
    string    日志类型
  log_configs.[N].enable
    boolean    是否采集
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "log_configs": [
    {
      "enable": false,
      "name": "coredns"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
