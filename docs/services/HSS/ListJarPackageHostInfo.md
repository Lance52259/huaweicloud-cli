# ListJarPackageHostInfo

查询指定中间件的服务器列表，通过传入中间件名称参数，返回对应的中间件服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/midwares/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file_name
    required    string    query    **参数解释**:
    文件名称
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
  --host_ip
    optional    string    query    **参数解释**:
    服务器IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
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
    不涉及
    **取值范围**:
    - true：模糊匹配
    - false：精确匹配
    
    **默认取值**:
    false
```

## 请求示例

1. 执行 `hcloud HSS ListJarPackageHostInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListJarPackageHostInfo --skeleton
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
    "file_name": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "part_match": true
  }
}
```

```bash
hcloud HSS ListJarPackageHostInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**
    包含该中间件的服务器总数
    **取值范围**:
    字符长度0-10000位
  data_list.[N].agent_id
    string    **参数解释**
    agent_id
    **取值范围**:
    字符长度1-64位
  data_list.[N].host_id
    string    **参数解释**
    主机id
    **取值范围**:
    字符长度0-128位
  data_list.[N].host_name
    string    **参数解释**
    服务器名称
    **取值范围**:
    字符长度0-256位
  data_list.[N].host_ip
    string    **参数解释**
    服务器ip
    **取值范围**:
    字符长度0-128位
  data_list.[N].file_name
    string    **参数解释**
    文件名称
    **取值范围**:
    字符长度0-256位
  data_list.[N].name
    string    **参数解释**
    中间件包名称(不带后缀)
    **取值范围**:
    字符长度0-256位"
  data_list.[N].catalogue
    string    **参数解释**
    中间件包类型
    **取值范围**:
    字符长度0-32位
  data_list.[N].file_type
    string    **参数解释**
    文件类型
    **取值范围**:
    字符长度0-32位
  data_list.[N].version
    string    **参数解释**
    中间件包版本
    **取值范围**:
    字符长度0-64位
  data_list.[N].path
    string    **参数解释**
    中间件包路径
    **取值范围**:
    字符长度0-512位
  data_list.[N].hash
    string    **参数解释**
    中间件包hash
    **取值范围**:
    字符长度0-512位
  data_list.[N].size
    integer    **参数解释**
    中间件包大小
    **取值范围**:
    取值0-2147483647
  data_list.[N].uid
    integer    **参数解释**
    uid
    **取值范围**:
    取值0-2147483647
  data_list.[N].gid
    integer    **参数解释**
    gid
    **取值范围**:
    取值0-2147483647
  data_list.[N].mode
    string    **参数解释**
    文件权限
    **取值范围**:
    字符长度0-32位
  data_list.[N].pid
    integer    **参数解释**
    进程id
    **取值范围**:
    取值0-2147483647
  data_list.[N].proc_path
    string    **参数解释**
    进程可执行文件路径
    **取值范围**:
    字符长度0-1024位
  data_list.[N].container_id
    string    **参数解释**
    容器实例id
    **取值范围**:
    字符长度0-128位
  data_list.[N].container_name
    string    **参数解释**
    容器名称
    **取值范围**:
    字符长度0-256位
  data_list.[N].package_path
    string    **参数解释**
    包路径
    **取值范围**:
    字符长度0-1024位
  data_list.[N].is_embedded
    integer    **参数解释**
    是否是嵌套包
    **取值范围**:
    - 0: 不是嵌套包
    - 1: 是嵌套包
  data_list.[N].record_time
    integer    **参数解释**
    扫描时间
    **取值范围**:
    取值0-4070880000000
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "2d0fe7824005bf001220ad9d892e86f8af44a7d3608dab11165008ce439d3583",
      "catalogue": "util",
      "container_id": "",
      "container_name": "aaaa",
      "file_name": "rt.jar",
      "file_type": "jar",
      "gid": 0,
      "hash": "04bf14e3b1da55d95561ca78cb29caa909410051dbe047e91ad6f5c1dedb8d6d",
      "host_id": "103ed820-62e5-4754-b0f8-3e47b6dd49d2",
      "host_ip": "192.168.1.76",
      "host_name": "正在测试勿删",
      "is_embedded": 0,
      "mode": "-rw-------",
      "name": "Java Runtime Environment",
      "package_path": "/CloudResetPwdUpdateAgent/depend/jre/bin/java",
      "path": "/CloudResetPwdUpdateAgent/depend/jre/lib/rt.jar",
      "pid": 1614,
      "proc_path": "/CloudResetPwdUpdateAgent/depend/jre/bin/java",
      "record_time": 1690513169986,
      "size": 128,
      "uid": 0,
      "version": "1.8.0_252"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
