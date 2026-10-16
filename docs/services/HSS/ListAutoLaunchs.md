# ListAutoLaunchs

查询自启动项的服务列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/auto-launchs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --name
    optional    string    query    **参数解释**:
    自启动项名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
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
    不涉及
    **取值范围**:
    - true：是
    - false：否
    
    **默认取值**:
    不涉及
  --type
    optional    string    query    **参数解释**:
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
```

## 请求示例

1. 执行 `hcloud HSS ListAutoLaunchs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAutoLaunchs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "part_match": true,
    "type": "value"
  }
}
```

```bash
hcloud HSS ListAutoLaunchs --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].name
    string    **参数解释**:
    自启动项名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].type
    integer    **参数解释**:
    自启动项类型
    **取值范围**:
    - 0：自启动服务
    - 1：定时任务
    - 2：预加载动态库
    - 3：Run注册表键
    - 4：开机启动文件夹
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
    字符长度1-128位
  data_list.[N].recent_scan_time
    integer    **参数解释**:
    最近扫描时间
    **取值范围**:
    最小值0，最大值9223372036854775807
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "9e742932bff2894e3d0869d03989b05cefb27a6cbc201d98c4465296xxxxxxxx",
      "hash": "xxxxxxxx227bffa0c04425ba6c8e0024046caa38dfbca6281b40109axxxxxxxx",
      "host_id": "3d0581a5-03b9-4311-9149-c026b0726a7e",
      "host_ip": "3d0581a5-03b9-4311-9149-c026b0726a7e",
      "host_name": "name",
      "name": "S12hostguard",
      "path": "/etc/hostguard",
      "recent_scan_time": 1668240858425,
      "run_user": "user",
      "type": 0
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
