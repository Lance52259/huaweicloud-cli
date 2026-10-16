# ListAssociateRegistries

获取镜像同步任务关联的镜像仓的信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/image-sync/tasks/{{task_id}}/registries`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    **参数解释**
    任务ID
    **约束限制**
    不涉及
    **取值范围**
    字符长度1-64位
    
    **默认取值**
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --registry_name
    optional    string    query    **参数解释**:
    仓库名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --registry_type
    optional    string    query    **参数解释**:
    镜像仓类型，不传默认返回所有类型。如果要查询多个类型，可以使用逗号分隔。
    **取值范围**:
    - Harbor harbor
    - Jfrog jfrog
    - SwrPrivate swr私有
    - SwrShared  swr共享
    - SwrEnterprise  swr企业
    - Other  其他仓库
  --sync_status
    optional    string    query    **参数解释**
    同步状态
    **约束限制**
    不涉及
    **取值范围**
    - finished ：同步完成。
    - running ：正在同步。
    - failed ：同步失败。
    
    **默认取值**
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListAssociateRegistries --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAssociateRegistries --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "registry_name": "value",
    "registry_type": "value",
    "sync_status": "value"
  }
}
```

```bash
hcloud HSS ListAssociateRegistries --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].registry_id
    string    镜像仓库ID
  data_list.[N].registry_name
    string    镜像仓库名称
  data_list.[N].registry_type
    string    **参数解释**:
    镜像仓库类型
    **取值范围**:
    - SwrPrivate：swr私有。
    - SwrShared：swr共享。
    - SwrEnterprise：swr企业。
    - Harbor：harbor仓库。
    - Jfrog：jfrog仓库。
    - Other：其他仓库。
  data_list.[N].sync_status
    string    同步状态，包含如下3种。
      - finished ：同步完成。
      - running ：正在同步。
      - failed ：同步失败。
  data_list.[N].failed_reason
    string    失败原因
  total_num
    integer    同步任务关联的镜像仓总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "registry_id": "mock-registry-id-swr-private",
      "registry_name": "Swr-private",
      "registry_type": "SwrPrivate",
      "sync_status": "finished"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
