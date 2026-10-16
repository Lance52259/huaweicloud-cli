# RestartCluster

该接口可以用于重启当前集群拥有的全部节点类型，或部分节点类型组合的节点。

- 云服务：CSS（CSS）
- 接口版本：v2
- 请求方式：`POST /v2.0/{{project_id}}/clusters/{{cluster_id}}/restart`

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
    required    string    body    操作角色。参数范围：
    - node
    - role
  --value
    required    string    body    操作参数。参数说明：
    
    - 当操作角色为node时，value为节点ID,通过[查询集群详情](ShowClusterDetail.xml)获取instances中的id属性。
    
    - 当操作角色为role时，value为节点类型(ess、ess-master、ess-client、ess-cold)的多种不同组合。
```

## 请求示例

```bash
hcloud CSS RestartCluster/v2 --cli-profile=profileName --project_id=value --cluster_id=value --type=value --value=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
