# ListApps

查询软件的服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_name
    optional    string    query    **参数解释**:
    软件名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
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
  --host_id
    optional    string    query    **参数解释**:
    服务器的唯一标识ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --host_ip
    optional    string    query    **参数解释**:
    服务器IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --install_dir
    optional    string    query    **参数解释**:
    安装目录
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-512位
    **默认取值**:
    不涉及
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
  --part_match
    optional    boolean    query    **参数解释**:
    是否模糊匹配
    **约束限制**:
    boolean类型
    **取值范围**:
    不涉及
    **默认取值**:
    不涉及
  --version
    optional    string    query    **参数解释**:
    软件版本号
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListApps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListApps --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "category": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "install_dir": "value",
    "limit": 1,
    "offset": 1,
    "part_match": true,
    "version": "value"
  }
}
```

```bash
hcloud HSS ListApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].agent_id
    string    **参数解释**：
    agent ID
    **取值范围**：
    不涉及
  data_list.[N].host_id
    string    **参数解释**：
    服务器 ID
    **取值范围**：
    不涉及
  data_list.[N].host_name
    string    **参数解释**：
    服务器名称
    **取值范围**：
    不涉及
  data_list.[N].host_ip
    string    **参数解释**：
    服务器 IP
    **取值范围**：
    不涉及
  data_list.[N].app_name
    string    **参数解释**：
    软件名称
    **取值范围**：
    不涉及
  data_list.[N].version
    string    **参数解释**：
    软件版本
    **取值范围**：
    不涉及
  data_list.[N].install_dir
    string    **参数解释**：
    软件安装路径
    **取值范围**：
    不涉及
  data_list.[N].container_id
    string    **参数解释**：
    容器 ID
    **取值范围**：
    不涉及
  data_list.[N].container_name
    string    **参数解释**：
    容器名称
    **取值范围**：
    不涉及
  data_list.[N].recent_scan_time
    integer    **参数解释**
    最近扫描时间
    **取值范围**
    不涉及
  data_list.[N].update_time
    integer    **参数解释**
    更新时间
    **取值范围**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "c9bed5397db449ebdfba15e85fcfc36accee125c68954daf5cab0528bab59bd8",
      "app_name": "acl",
      "container_id": "ce794b8a6071f5fd7e4d142dab7b36bedf2c7a4f6083fb82e5bbc82709b50018",
      "container_name": "hss_imagescan_W73V1WO6",
      "host_id": "55dac7fe-d81b-43bc-a4a7-4710fe673972",
      "host_ip": "192.168.0.126",
      "host_name": "xxxx",
      "install_dir": "test",
      "recent_scan_time": 1668506044147,
      "update_time": 1668150671981,
      "version": "2.2.51-14.eulerosv2r7"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
