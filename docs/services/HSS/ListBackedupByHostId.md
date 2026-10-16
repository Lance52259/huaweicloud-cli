# ListBackedupByHostId

查询备份列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/ransomware/backup/{{host_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --host_id
    required    string    path    **参数解释**:
    主机ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
    **默认取值**:
    不涉及
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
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
  --last_days
    optional    integer    query    **参数解释**:
    查询时间范围
    **约束限制**:
    不涉及
    **取值范围**:
    取值1-30
    **默认取值**:
    不涉及
  --name
    optional    string    query    **参数解释**:
    备份名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-65535位
    **默认取值**:
    不涉及
  --status
    optional    string    query    **参数解释**:
    状态
    **约束限制**:
    不涉及
    **取值范围**:
    - available：可用
    - protecting：保护中
    - deleting：删除中
    - restoring：恢复中
    - error：异常
    - waiting_protect：等待保护
    - waiting_delete：等待删除
    - waiting_restore：等待恢复
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListBackedupByHostId --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListBackedupByHostId --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "last_days": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud HSS ListBackedupByHostId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**
    总数
    **取值范围**
    取值0-2147483647
  data_list.[N].backup_id
    string    **参数解释**
    备份ID
    **取值范围**
    字符长度0-65535位
  data_list.[N].backup_name
    string    **参数解释**
    备份名称
    **取值范围**
    字符长度0-65535位
  data_list.[N].backup_status
    string    **参数解释**
    备份状态
    **取值范围**
    字符长度0-65535位
  data_list.[N].create_time
    integer    **参数解释**
    创建时间
    **取值范围**
    取值0-2147483647
  data_list.[N].os_images_data.[N].image_id
    string    **参数解释**
    备份注册镜像ID
    **取值范围**
    字符长度0-256位
  data_list.[N].backup_tag
    integer    **参数解释**
    备份标识
    **取值范围**
    - 0：定时周期
    - 1：勒索加密
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "backup_id": "id",
      "backup_name": "name",
      "backup_status": "status",
      "backup_tag": 1,
      "create_time": 0,
      "os_images_data": [
        {
          "image_id": "image_id"
        }
      ]
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
