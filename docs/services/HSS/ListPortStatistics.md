# ListPortStatistics

查询开放端口列表，支持通过传入端口或协议类型查询服务器数。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/port/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    optional    string    query    **参数解释**:
    类别
    **约束限制**:
    不涉及
    **取值范围**:
    - host：主机
    - container：容器
    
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
  --port
    optional    integer    query    **参数解释**:
    端口号，该字段用来进行精确匹配
    **约束限制**:
    与port_string同时使用的话，二者有包含关系则按精确匹配，无包含关系则结果为空
    **取值范围**:
    最小值1，最大值65535
    **默认取值**:
    不涉及
  --port_string
    optional    string    query    **参数解释**:
    端口字符串，该字段用来进行模糊匹配
    **约束限制**:
    与port同时使用的话，二者有包含关系则按精确匹配，无包含关系则结果为空
    **取值范围**:
    最小值1，最大值65535
    **默认取值**:
    不涉及
  --sort_dir
    optional    string    query    **参数解释**:
    排序的顺序
    **约束限制**:
    不涉及
    **取值范围**:
      - asc：正序
      - desc：倒序
    
    **默认取值**:
    正序排序
  --sort_key
    optional    string    query    **参数解释**:
    排序的key值，目前支持按照端口号port排序
    **约束限制**:
    不涉及
    **取值范围**:
    - port: 端口号
    
    **默认取值**:
    不涉及
  --status
    optional    string    query    **参数解释**:
    端口状态
    **约束限制**:
    不涉及
    **取值范围**:
    - danger: 危险端口
    - normal: 正常端口
    - unknown: 无已知危险的端口
    
    **默认取值**:
    不涉及
  --type
    optional    string    query    **参数解释**:
    端口类型
    **约束限制**:
    不涉及
    **取值范围**:
    - UDP
    - UDP6
    - TCP
    - TCP6
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListPortStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListPortStatistics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "port": 1,
    "port_string": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "type": "value"
  }
}
```

```bash
hcloud HSS ListPortStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    开放端口总数
    **取值范围**:
    最小值0， 最大值10000
  data_list.[N].port
    integer    **参数解释**:
    端口号
    **取值范围**:
    最小值0，最大值65535
  data_list.[N].type
    string    **参数解释**:
    端口类型
    **取值范围**:
    - UDP
    - UDP6
    - TCP
    - TCP6
  data_list.[N].num
    integer    **参数解释**:
    端口数量
    **取值范围**:
    最小值0，最大值65535
  data_list.[N].status
    string    **参数解释**:
    危险类型
    **取值范围**:
    - danger: 危险端口
    - normal: 正常端口
    - unknown: 无已知危险的端口
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "num": 4,
      "port": 123,
      "status": "danger",
      "type": "UDP"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
