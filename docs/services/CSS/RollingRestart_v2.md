# RollingRestart

该接口会一个一个重启节点，在索引数量比较多的情况下耗时较长

>仅当集群的节点数量（含Master节点、Client节点和冷数据节点）大于3时，才支持滚动重启

- 云服务：CSS（CSS）
- 接口版本：v2
- 请求方式：`POST /v2.0/{{project_id}}/clusters/{{cluster_id}}/rolling-restart`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定重启集群ID。
  --type
    required    string    body    操作角色。type的值只能为role。
  --value
    required    string    body    实例类型（选择实例类型时至少需要一个数据节点），多个类型使用逗号隔开。例如:
    
    - ess-master对应Master节点。
    - ess-client对应Client节点。
    - ess-cold对应冷数据节点。
    - ess对应数据节点。
    - all对应所有节点。
```

## 请求示例

```bash
hcloud CSS RollingRestart/v2 --cli-profile=profileName --project_id=value --cluster_id=value --type=value --value=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
