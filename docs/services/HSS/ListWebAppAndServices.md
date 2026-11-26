# ListWebAppAndServices

查询指定Web服务、Web应用、数据库的服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/web-app-and-services`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --catalogue
    required    string    query    **参数解释**:
    资产类型
    **约束限制**:
    不涉及
    **取值范围**:
    - web_cms：web应用
    - web_service：web服务
    - database：数据库
    
    **默认取值**:
    不涉及
  --category
    required    string    query    **参数解释**:
    资产类别
    **约束限制**:
    不涉及
    **取值范围**:
    - host：主机资产
    - container：容器资产
    - serverless：Serverless安全场景
    
    **默认取值**:
    host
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
    服务器id(可选)，可让用户根据主机id搜索
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64
    **默认取值**:
    不涉及
  --host_ip
    optional    string    query    **参数解释**:
    服务器ip(可选)，可让用户根据主机ip搜索
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称(可选)，可让用户根据主机名字搜索
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256
    **默认取值**:
    不涉及
  --install_dir
    optional    string    query    **参数解释**:
    web应用，web服务或数据库安装目录，可让用户根据安装目录搜索
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256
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
    web应用，web服务或数据库名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256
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
    是否模糊匹配，默认false表示精确匹配
    **约束限制**:
    不涉及
    **取值范围**:
    - true：模糊匹配
    - false：精确匹配
    
    **默认取值**:
    false
  --version
    optional    string    query    **参数解释**:
    web应用，web服务或数据库版本，可让用户根据版本搜索
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListWebAppAndServices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListWebAppAndServices --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "catalogue": "value",
    "category": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "install_dir": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "part_match": true,
    "version": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListWebAppAndServices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**
    总数
    **取值范围**
    最小值0，最大值300000
  data_list.[N].catalogue
    string    **参数解释**:
    web应用、web服务、数据库资产指纹种类
    **取值范围**:
    字符长度0-64
  data_list.[N].name
    string    **参数解释**:
    资产指纹名字
    **取值范围**:
    字符长度0-64
  data_list.[N].version
    string    **参数解释**:
    资产指纹版本
    **取值范围**:
    字符长度0-64
  data_list.[N].agent_id
    string    **参数解释**
    agent id
    **取值范围**
    字符长度1-64
  data_list.[N].install_path
    string    **参数解释**
    安装路径
    **取值范围**
    字符长度0-256
  data_list.[N].config_path
    string    **参数解释**
    配置文件路径
    **取值范围**
    字符长度0-256
  data_list.[N].uid
    integer    **参数解释**:
    uid
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].gid
    integer    **参数解释**:
    gid
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].mode
    string    **参数解释**:
    资产指纹文件权限
    **取值范围**:
    字符长度1-32
  data_list.[N].ctime
    integer    **参数解释**:
    资产指纹文件最近状态改变时间
    **取值范围**:
    最小值0，最大值2^63-1
  data_list.[N].mtime
    integer    **参数解释**:
    资产指纹文件最近修改时间
    **取值范围**:
    最小值0，最大值2^63-1
  data_list.[N].atime
    integer    **参数解释**:
    资产指纹文件最近访问时间
    **取值范围**:
    最小值0，最大值2^63-1
  data_list.[N].pid
    integer    **参数解释**:
    pid
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].proc_path
    string    **参数解释**:
    资产指纹进程路径
    **取值范围**:
    字符长度0-256
  data_list.[N].container_id
    string    **参数解释**:
    容器id
    **取值范围**:
    字符长度0-256
  data_list.[N].container_name
    string    **参数解释**:
    容器名称
    **取值范围**:
    字符长度0-256
  data_list.[N].record_time
    integer    **参数解释**:
    资产指纹扫描时间
    **取值范围**:
    最小值0，最大值2^63-1
  data_list.[N].host_id
    string    **参数解释**
    主机id
    **取值范围**
    字符长度1-64
  data_list.[N].host_name
    string    **参数解释**
    服务器名称
    **取值范围**
    字符长度1-64
  data_list.[N].host_ip
    string    **参数解释**
    服务器ip
    **取值范围**
    字符长度1-64
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "64cdb070d5497fa64b1482ce5d91580006615f20eb373d7377ad6f34015ce49f",
      "atime": 1743392605,
      "catalogue": "database",
      "config_path": "/etc/my.cnf",
      "container_id": "",
      "container_name": "",
      "ctime": 1739346659,
      "gid": 0,
      "host_id": "44ba96ad-91e4-40d7-9f51-34f999755712",
      "host_ip": "192.168.0.77",
      "host_name": "test-lmh-005",
      "install_path": "/usr/sbin",
      "mode": "dr-xr-xr-x",
      "mtime": 1739346659,
      "name": "mysql",
      "pid": 1310,
      "proc_path": "/usr/sbin/mysqld",
      "record_time": 1743972146053,
      "uid": 0,
      "version": "5.7.22"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
