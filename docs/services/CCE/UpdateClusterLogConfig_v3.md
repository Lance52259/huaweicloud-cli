# UpdateClusterLogConfig

用户可以选择集群管理节点上哪些组件的日志上报LTS

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`PUT /api/v3/projects/{{project_id}}/cluster/{{cluster_id}}/log-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --log_configs.[N].enable
    optional    boolean    body    **参数解释**：
    是否采集
    **约束限制**：
    不涉及
    **取值范围**：
    - true：开启日志采集
    - false：关闭采集日志
    
    **默认取值**：
    不涉及
  --log_configs.[N].name
    optional    string    body    **参数解释**：
    日志类型
    **约束限制**：
    必须为 **kube-apiserver**、**kube-controller-manager**、**kube-scheduler**、**audit** 或者系统插件名称
    **取值范围**：
    - kube-apiserver：采集kube-apiserver组件日志
    - kube-controller-manager：采集kube-controller-manager日志
    - kube-scheduler：采集kube-scheduler日志
    - audit：采集审计日志
    - 系统插件名称：采集插件日志
    
    **默认取值**：
    不涉及
  --log_configs.[N].type
    optional    string    body    **参数解释**：
    组件类型 , 合法取值为control，audit，system-addon。
    **约束限制**：
    - 仅组件类型为系统插件类型时返回该参数
    - 作为**配置集群日志**接口更新参数时，如果要采集系统插件日志则必须声明为**system-addon**
    
    **取值范围**：
    - control: 控制面组件日志。
    - audit: 控制面审计日志。
    - system-addon: 系统插件日志。
    
    **默认取值**：
    不涉及
  --ttl_in_days
    optional    integer    body    **参数解释**： 
    存储时长，单位：天。 
    **约束限制**： 
    不涉及 
    **取值范围**：
    0-30 
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CCE UpdateClusterLogConfig/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE UpdateClusterLogConfig/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "log_configs": [
      {
        "enable": true,
        "name": "value",
        "type": "value"
      }
    ],
    "ttl_in_days": 1
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE UpdateClusterLogConfig/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ttl_in_days
    integer    **参数解释**： 
    存储时长，单位：天。 
    **约束限制**： 
    不涉及 
    **取值范围**：
    0-30 
    **默认取值**：
    不涉及
  log_configs.[N].name
    string    **参数解释**：
    日志类型
    **约束限制**：
    必须为 **kube-apiserver**、**kube-controller-manager**、**kube-scheduler**、**audit** 或者系统插件名称
    **取值范围**：
    - kube-apiserver：采集kube-apiserver组件日志
    - kube-controller-manager：采集kube-controller-manager日志
    - kube-scheduler：采集kube-scheduler日志
    - audit：采集审计日志
    - 系统插件名称：采集插件日志
    
    **默认取值**：
    不涉及
  log_configs.[N].enable
    boolean    **参数解释**：
    是否采集
    **约束限制**：
    不涉及
    **取值范围**：
    - true：开启日志采集
    - false：关闭采集日志
    
    **默认取值**：
    不涉及
  log_configs.[N].type
    string    **参数解释**：
    组件类型 , 合法取值为control，audit，system-addon。
    **约束限制**：
    - 仅组件类型为系统插件类型时返回该参数
    - 作为**配置集群日志**接口更新参数时，如果要采集系统插件日志则必须声明为**system-addon**
    
    **取值范围**：
    - control: 控制面组件日志。
    - audit: 控制面审计日志。
    - system-addon: 系统插件日志。
    
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "log_configs": [
    {
      "enable": true,
      "name": "kube-apiserver"
    },
    {
      "enable": false,
      "name": "kube-controller-manager"
    },
    {
      "enable": false,
      "name": "kube-scheduler"
    },
    {
      "enable": true,
      "name": "volcano",
      "type": "system-addon"
    },
    {
      "enable": false,
      "name": "coredns",
      "type": "system-addon"
    },
    {
      "enable": false,
      "name": "everest",
      "type": "system-addon"
    }
  ],
  "ttl_in_days": 7
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
