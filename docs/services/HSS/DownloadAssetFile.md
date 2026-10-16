# DownloadAssetFile

导出资产指纹信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/asset/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_type
    required    string    query    **参数解释**:
    资产指纹类型
    **约束限制**:
    不涉及
    **取值范围**:
    - users         ：账号
    - auto_launch   ：自启动项
    - database      ：数据库
    - jar_package   ：中间件
    - port          ：开放端口
    - process       ：进程
    - web_cms       ：web应用
    - web_framework ：web框架
    - web_service   ：web服务
    - web_site      ：web站点
    - app           ：软件
    - kernel_module ：内核模块
    
    **默认取值**:
    不涉及
  --category
    required    string    query    **参数解释**:
    类别
    **约束限制**:
    不涉及
    **取值范围**:
    - host     ：主机
    - container：容器
    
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
  --export_headers.[N].[N]
    required    array<string>    body    **参数解释**:
    导出数据表头信息详情
    **约束限制**:
    表头信息应为如下格式[[字段1,表头1显示名称],[字段2,表头2显示名称],[字段3,表头3显示名称]]
    **取值范围**:
    可从如下取值中选取部分或全部组成表头信息
    所有资产都有如下字段：
    - host_name：主机服务器名
    - host_ip：主机ip
    其他资产类别特有字段：
    - users
      - user_name：用户名
      - login_permission：是否有登录权限
      - root_permission：是否有root权限
      - user_group_name：用户组
      - user_home_dir：用户目录
      - shell：用户启动shell
      - recent_scan_time：最近扫描时间
      - first_scan_time：首次扫描时间
      - container_id：容器id
      - container_name：容器名称
    - auto_launch
      - name：名称
      - type：类型
      - path：文件路径
      - hash：文件hash
      - run_user：运行用户
      - recent_scan_time：最近扫描时间
      - container_id：容器id
      - container_name：容器名称
    - database
    - web_cms
    - web_service
      - name：软件名称
      - version：软件版本
      - install_path：安装路径
      - config_path：配置文件路径
      - uid：用户id
      - mode：软件文件权限
      - pid：软件进程id
      - proc_path：软件进程路径
      - record_time：扫描时间
      - container_id：容器id
      - container_name：容器名称
    - jar_package
      - name：名称
      - file_name：文件名
      - catalogue：类别
      - file_type：文件类型
      - version：版本
      - path：文件路径
      - hash：文件hash
      - uid：用户id
      - gid：用户组id
      - mode：文件权限
      - pid：进程id
      - proc_path：进程路径
      - is_embedded：是否为内层jar包
      - package_path：外层jar包路径
      - record_time：扫描时间
      - container_id：容器id
      - container_name：容器名称
    - port
      - port_status：端口是否需要处理
      - port：端口号
      - type：类型
      - pid：进程ID
      - path：程序文件路径
      - laddr：监听的ip
      - container_id：容器id
      - container_name：容器名称
    - process
      - process_path：进程路径
      - launch_params：启动参数
      - launch_time：启动时间
      - user_name：运行用户
      - run_permission：运行权限
      - process_pid：进程ID
      - hash：文件hash
      - container_id：容器id
      - container_name：容器名称
    - web_framework
      - name：名称
      - file_name：文件名
      - catalogue：类别
      - file_type：文件类型
      - version：版本
      - path：文件路径
      - hash：文件hash
      - uid：用户id
      - gid：用户组id
      - mode：文件权限
      - pid：进程id
      - proc_path：进程路径
      - record_time：扫描时间
      - container_id：容器id
      - container_name：容器名称
    - web_site
      - domain：对外域名
      - port：对外端口号
      - url_path：url路径
      - path：web目录
      - mode：web目录文件权限
      - uid：用户id
      - record_time：扫描时间
      - is_https：是否为https
      - pid：进程id
      - cert_issuer：SSL证书颁发者
      - cert_user：SSL证书使用者
      - cert_issue_time：SSL证书颁发时间
      - cert_expired_time：SSL证书到期时间
      - container_id：容器id
      - container_name：容器名称
    - app
      - app_name：软件名称
      - version：版本号
      - update_time：更新时间
      - recent_scan_time：最近扫描时间
      - container_id：容器id
      - container_name：容器名称
    - kernel_module
      - name：名称
      - version：版本
      - srcversion：源码版本
      - desc：描述
      - path：文件路径
      - size：文件大小
      - mode：文件权限
      - uid：用户id
      - ctime：文件创建时间
      - mtime：最后修改时间
      - hash：文件hash
      - record_time：扫描时间
    **默认取值**:
    不涉及
  --search_param
    optional    string    body    **参数解释**:
    查询条件，json格式字符串，如{\"port_string\": \"8080\"}
    **约束限制**:
    如下接口的请求参数的json格式
    - users         ：/v5/{project_id}/asset/users
    - auto_launch   ：/v5/{project_id}/asset/auto-launchs
    - database      ：/v5/{project_id}/asset/web-app-and-services
    - jar_package   ：/v5/{project_id}/asset/midwares/detail
    - port          ：/v5/{project_id}/asset/ports/detail
    - process       ：/v5/{project_id}/asset/processes/detail
    - web_cms       ：/v5/{project_id}/asset/web-app-and-services
    - web_framework ：/v5/{project_id}/asset/host/web-framework
    - web_service   ：/v5/{project_id}/asset/web-app-and-services
    - web_site      ：/v5/{project_id}/asset/host/web-site
    - app           ：/v5/{project_id}/asset/apps
    - kernel_module ：/v5/{project_id}/asset/host/kernel-module
    
    **取值范围**:
    字符长度0-128
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS DownloadAssetFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS DownloadAssetFile --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "export_headers": [
      {}
    ],
    "search_param": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_type": "value",
    "category": "value",
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS DownloadAssetFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    **参数解释**：
    导出任务ID
    **取值范围**：
    字符长度0-128位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "513d9747-6059-495f-be82-2db216e643ae"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
