# ExecuteRedistributionCluster

该接口用于集群扩容后将老节点数据均匀分布到新扩节点的数据重分布操作，数据“重分布”后将大大提升业务响应速率。
重分布功能DWS 2.0 8.1.1.200及以上集群版本支持。
离线调度重分布模式在8.2.0及以上版本将不再支持。
只有在扩容之后，集群任务信息为“待重分布”状态时才能手动使用“重分布”功能，其他时段该功能不可使用。
在扩容阶段也可以选择重分布模式等高级配置，详情参见设置高级配置。
重分布队列的排序依据表的relpage大小进行，为确保relpage大小正确，建议在重分布之前对需要重分布的表执行analyze操作。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters/{{cluster_id}}/redistribution`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --parallel_jobs
    required    integer    body    **参数解释**：
    重分布并发数。
    **约束限制**：
    不涉及。
    **取值范围**：
    4~200
    **默认取值**：
    4
  --redis_mode
    required    string    body    **参数解释**：
    重分布模式
    **约束限制**：
    不涉及。
    **取值范围**：
    online：在线重分布；
    offline：离线重分布；
    **默认取值**：
    offline
```

## 请求示例

```bash
hcloud DWS ExecuteRedistributionCluster --cli-profile=profileName --project_id=value --cluster_id=value --parallel_jobs=1 --redis_mode=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    **参数解释**：
    请求成功时的空白响应。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
