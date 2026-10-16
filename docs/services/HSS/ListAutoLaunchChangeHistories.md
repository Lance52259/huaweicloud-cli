# ListAutoLaunchChangeHistories

获取自启动项的历史变动记录。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/auto-launch/change-history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --auto_launch_name
    optional    string    query    **参数解释**:
    自启动项名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --end_time
    optional    integer    query    **参数解释**:
    结束时间，13位时间戳
    **约束限制**:
    需大于等于begin_time，未传begin_time时默认从时间戳0开始查询
    **取值范围**:
    最小值0，最大值9223372036854775807（UTC时区，从1970-01-01 00:00:00开始计算）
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
  --sort_dir
    optional    string    query    **参数解释**:
    排序方式，默认为降序，当sort_key为按照recent_scan_time排序时，根据当前值决定升序还是降序，当sort_key为其他值时均为降序
    **约束限制**:
    不涉及
    **取值范围**:
    - asc：升序
    - desc：降序
    
    **默认取值**:
    不涉及
  --sort_key
    optional    string    query    **参数解释**:
    排序的key值，目前只支持按照recent_scan_time排序，按照recent_scan_time排序时，根据sort_dir的值决定升序还是降序
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --start_time
    optional    integer    query    **参数解释**:
    开始时间，13位时间戳
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值9223372036854775807
    **默认取值**:
    不涉及
  --type
    optional    integer    query    **参数解释**:
    自启动项类型
    **约束限制**:
    不涉及
    **取值范围**:
    - 0：自启动服务
    - 1：定时任务
    - 2：预加载动态库
    - 3：Run注册表键
    - 4：开机启动文件夹
    
    **默认取值**:
    不涉及
  --variation_type
    optional    string    query    **参数解释**:
    变更类型
    **约束限制**:
    不涉及
    **取值范围**:
    - add：新建
    - delete：删除
    - modify：修改
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListAutoLaunchChangeHistories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAutoLaunchChangeHistories --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "auto_launch_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "start_time": 1,
    "type": 1,
    "variation_type": "value"
  }
}
```

```bash
hcloud HSS ListAutoLaunchChangeHistories --cli-profile=profileName --cli-jsonInput=request.json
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
    string    **参数解释**:
    主机上安装的杀毒Agent的唯一标识ID，用于关联主机与杀毒服务
    **取值范围**:
    字符长度1-64位
  data_list.[N].variation_type
    string    **参数解释**:
    变更类型
    **取值范围**:
    - add：新建
    - delete：删除
    - modify：修改
  data_list.[N].type
    integer    **参数解释**:
    自启动项类型
    **取值范围**:
    - 0：自启动服务
    - 1：定时任务
    - 2：预加载动态库
    - 3：Run注册表键
    - 4：开机启动文件夹
  data_list.[N].host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].host_ip
    string    **参数解释**:
    服务器IP
    **取值范围**:
    字符长度1-128位
  data_list.[N].path
    string    **参数解释**:
    自启动项的路径
    **取值范围**:
    字符长度1-256位
  data_list.[N].hash
    string    **参数解释**:
    采用sha256算法生成的文件hash值
    **取值范围**:
    字符长度1-128位
  data_list.[N].run_user
    string    **参数解释**:
    运行用户
    **取值范围**:
    字符长度1-64位
  data_list.[N].name
    string    **参数解释**:
    自启动项名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].recent_scan_time
    integer    **参数解释**:
    最近更新时间，13位时间戳
    **取值范围**:
    最小值0，最大值9223372036854775807
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "d83c7be8a106485a558f97446617443b87604c8116e3cf0453c2a44exxxxxxxx",
      "hash": "xxxxxxxx227bffa0c04425ba6c8e0024046caa38dfbca6281b40109axxxxxxxx",
      "host_id": "host_id",
      "host_ip": "host_ip",
      "host_name": "host_name",
      "name": "S12hostguard",
      "path": "/path",
      "recent_scan_time": 1668246126302,
      "run_user": "SYSTEM",
      "type": 0,
      "variation_type": "add"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
