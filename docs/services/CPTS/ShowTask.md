# ShowTask

查询任务（旧版）

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    integer    path    任务id
```

## 请求示例

```bash
hcloud CPTS ShowTask --cli-profile=profileName --project_id=value --task_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  message
    string    响应消息
  taskInfo.bench_concurrent
    integer    基准并发
  taskInfo.case_list.[N].case_id
    integer    用例id
  taskInfo.case_list.[N].name
    string    用例名称
  taskInfo.case_list.[N].case_type
    integer    用例类型（0：常规用例；）
  taskInfo.case_list.[N].contents.[N].content_id
    integer    事务id，若不为0表示此卡片为事务；为0表示非事务
  taskInfo.case_list.[N].contents.[N].content.[N].content_type
    integer    用例卡片类型（1：思考时间；2：报文；3：检查点；4：变量提取）
  taskInfo.case_list.[N].contents.[N].content.[N].content.body_type
    integer    body类型（0：字符串；1：form-data格式；3：x-www-form-urlencoded格式）
  taskInfo.case_list.[N].contents.[N].content.[N].content.bodys.[N]
    array<object>    bodys
  taskInfo.case_list.[N].contents.[N].content.[N].content.check_end_length
    object    TCP/UDP协议返回数据长度
  taskInfo.case_list.[N].contents.[N].content.[N].content.check_end_str
    object    TCP/UDP协议返回结束符
  taskInfo.case_list.[N].contents.[N].content.[N].content.check_end_type
    object    TCP/UDP协议返回结束类型，1：返回数据长度；2：结束符
  taskInfo.case_list.[N].contents.[N].content.[N].content.connect_timeout
    integer    超时时间
  taskInfo.case_list.[N].contents.[N].content.[N].content.connect_type
    integer    连接设置，当前版本已未使用
  taskInfo.case_list.[N].contents.[N].content.[N].content.headers.[N].key
    string    键
  taskInfo.case_list.[N].contents.[N].content.[N].content.headers.[N].value
    string    值
  taskInfo.case_list.[N].contents.[N].content.[N].content.http_version
    string    HTTP版本
  taskInfo.case_list.[N].contents.[N].content.[N].content.method
    string    HTTP方法
  taskInfo.case_list.[N].contents.[N].content.[N].content.name
    string    用例名称
  taskInfo.case_list.[N].contents.[N].content.[N].content.protocol_type
    integer    协议类型（1：HTTP；2：HTTPS；3：TCP；4：UDP；7：HLS/RTMP；9：WebSocket；10：HTTP-FLV）
  taskInfo.case_list.[N].contents.[N].content.[N].content.return_timeout
    integer    响应超时
  taskInfo.case_list.[N].contents.[N].content.[N].content.return_timeout_param
    string    响应超时参数
  taskInfo.case_list.[N].contents.[N].content.[N].content.url
    string    请求地址
  taskInfo.case_list.[N].contents.[N].content.[N].content.rtmp_url
    string    rtmp地址
  taskInfo.case_list.[N].contents.[N].content.[N].content.flv_url
    string    flv地址
  taskInfo.case_list.[N].contents.[N].content.[N].content.bitrate_type
    integer    分辨率策略
  taskInfo.case_list.[N].contents.[N].content.[N].content.duration
    integer    持续时间
  taskInfo.case_list.[N].contents.[N].content.[N].content.retry_delay
    integer    HLS重试延迟时间
  taskInfo.case_list.[N].contents.[N].content.[N].content.retry_time
    integer    HLS重试次数
  taskInfo.case_list.[N].contents.[N].index
    integer    排序索引标识
  taskInfo.case_list.[N].contents.[N].selected_temp_name
    string    选择的事务或者用例名称
  taskInfo.case_list.[N].contents.[N].data
    object    数据（循环、条件控制器作用的数据）
  taskInfo.case_list.[N].contents.[N].data_type
    integer    数据指令类型（0：默认请求卡片；1：数据指令；201：循环指令；202：条件指令；301：集合点[；203：vu百分比控制器；204：吞吐量控制器；302：插件请求](tag:hws,hws_hk)）
  taskInfo.case_list.[N].contents.[N].conditions
    object    若类型为202:条件指令，该字段为条件配置
  taskInfo.case_list.[N].contents.[N].is_disabled
    boolean    是否禁用
  taskInfo.case_list.[N].for_loop_params.[N]
    array<object>    旧版本逻辑控制器字段，当前已未使用
  taskInfo.case_list.[N].increase_setting.[N]
    array<object>    梯度递增
  taskInfo.case_list.[N].stages.[N].operate_mode
    integer    压力阶段模式，0：时长模式；1：次数模式
  taskInfo.case_list.[N].stages.[N].name
    string    阶段名称
  taskInfo.case_list.[N].stages.[N].time
    integer    压测时长（单位：秒）
  taskInfo.case_list.[N].stages.[N].start_time
    integer    开始时间
  taskInfo.case_list.[N].stages.[N].end_time
    integer    结束时间
  taskInfo.case_list.[N].stages.[N].issue_num
    integer    最大并发数
  taskInfo.case_list.[N].stages.[N].count
    integer    次数模式发送总次数
  taskInfo.case_list.[N].stages.[N].pressure_mode
    integer    压力模式，0：并发模式；1：TPS模式；2：摸高模式；3：浪涌并发模式；4：浪涌TPS模式；5：震荡并发模式；6：震荡TPS模式；7：智能摸高模式
  taskInfo.case_list.[N].stages.[N].tps_value
    integer    TPS模式下TPS值
  taskInfo.case_list.[N].stages.[N].current_user_num
    integer    起始并发数
  taskInfo.case_list.[N].stages.[N].current_tps
    integer    起始tps值
  taskInfo.case_list.[N].stages.[N].voltage_regulating_mode
    integer    调压模式，0：自动调压模式；1：手动调压模式
  taskInfo.case_list.[N].stages.[N].maximum
    integer    浪涌/浪涌模式下最大并发数
  taskInfo.case_list.[N].stages.[N].minimum
    integer    浪涌/浪涌模式下最小并发数
  taskInfo.case_list.[N].stages.[N].loop_count
    integer    震荡/浪涌次数
  taskInfo.case_list.[N].stages.[N].max_duration
    integer    浪涌模式下峰值持续时间
  taskInfo.case_list.[N].stages.[N].ramp_up
    integer    摸高模式下爬坡时长（单位：秒）
  taskInfo.case_list.[N].stages.[N].peak_load_kpis.average_response_time.comparison
    string    比较符
  taskInfo.case_list.[N].stages.[N].peak_load_kpis.average_response_time.value
    integer    比较值
  taskInfo.case_list.[N].stages.[N].peak_load_kpis.success_rate.comparison
    string    比较符
  taskInfo.case_list.[N].stages.[N].peak_load_kpis.success_rate.value
    integer    比较值
  taskInfo.case_list.[N].stages.[N].step_duration
    integer    智能摸高模式下单步执行时长
  taskInfo.case_list.[N].stages.[N].step_size
    integer    智能摸高模式下递增并发数
  taskInfo.case_list.[N].status
    integer    状态，0：已删除；1：启用；2：禁用
  taskInfo.case_list.[N].temp_id
    integer    用例id
  taskInfo.case_list.[N].sort
    integer    排序字段
  taskInfo.case_list.[N].directory_id
    integer    用例所属目录id（旧版接口可不传）
  taskInfo.case_list.[N].setup_contents.[N].content_id
    integer    事务id，若不为0表示此卡片为事务；为0表示非事务
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content_type
    integer    用例卡片类型（1：思考时间；2：报文；3：检查点；4：变量提取）
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.body_type
    integer    body类型（0：字符串；1：form-data格式；3：x-www-form-urlencoded格式）
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.bodys.[N]
    array<object>    bodys
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.check_end_length
    object    TCP/UDP协议返回数据长度
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.check_end_str
    object    TCP/UDP协议返回结束符
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.check_end_type
    object    TCP/UDP协议返回结束类型，1：返回数据长度；2：结束符
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.connect_timeout
    integer    超时时间
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.connect_type
    integer    连接设置，当前版本已未使用
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.headers.[N].key
    string    键
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.headers.[N].value
    string    值
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.http_version
    string    HTTP版本
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.method
    string    HTTP方法
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.name
    string    用例名称
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.protocol_type
    integer    协议类型（1：HTTP；2：HTTPS；3：TCP；4：UDP；7：HLS/RTMP；9：WebSocket；10：HTTP-FLV）
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.return_timeout
    integer    响应超时
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.return_timeout_param
    string    响应超时参数
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.url
    string    请求地址
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.rtmp_url
    string    rtmp地址
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.flv_url
    string    flv地址
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.bitrate_type
    integer    分辨率策略
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.duration
    integer    持续时间
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.retry_delay
    integer    HLS重试延迟时间
  taskInfo.case_list.[N].setup_contents.[N].content.[N].content.retry_time
    integer    HLS重试次数
  taskInfo.case_list.[N].setup_contents.[N].index
    integer    排序索引标识
  taskInfo.case_list.[N].setup_contents.[N].selected_temp_name
    string    选择的事务或者用例名称
  taskInfo.case_list.[N].setup_contents.[N].data
    object    数据（循环、条件控制器作用的数据）
  taskInfo.case_list.[N].setup_contents.[N].data_type
    integer    数据指令类型（0：默认请求卡片；1：数据指令；201：循环指令；202：条件指令；301：集合点[；203：vu百分比控制器；204：吞吐量控制器；302：插件请求](tag:hws,hws_hk)）
  taskInfo.case_list.[N].setup_contents.[N].conditions
    object    若类型为202:条件指令，该字段为条件配置
  taskInfo.case_list.[N].setup_contents.[N].is_disabled
    boolean    是否禁用
  taskInfo.case_list.[N].user_replicas
    integer    执行器个数
  taskInfo.case_list.[N].collect_log_policy
    integer    日志采集策略（0-请求模式；1-用例模式）
  taskInfo.case_list.[N].link_app_list.[N]
    array<integer>    关联全链路应用列表
  taskInfo.case_list.[N].case_info.description
    string    用例描述信息
  taskInfo.case_list.[N].case_info.label_names.[N]
    array<string>    标签
  taskInfo.case_list.[N].case_info.preparation
    string    前置条件
  taskInfo.case_list.[N].case_info.rank
    integer    用例等级（0-L0；1-L1；2-L2；3-L3；4-L4；）
  taskInfo.case_list.[N].case_info.status_code
    integer    状态（0-新建；5-设计中；6-测试中；7-完成；）
  taskInfo.case_list.[N].case_info.steps.[N].expect_result
    string    步骤描述
  taskInfo.case_list.[N].case_info.steps.[N].test_step
    string    预期结果
  taskInfo.create_time
    string    创建时间
  taskInfo.description
    string    描述信息
  taskInfo.name
    string    任务名称
  taskInfo.operate_mode
    integer    任务模式（0：时长模式；1：次数模式；2：混合模式）
  taskInfo.project_id
    integer    任务所属工程id
  taskInfo.related_temp_running_data.[N].task_run_info_id
    integer    运行任务id，即报告id。启动任务（更新任务状态或批量启停任务）接口，会返回运行任务id。
  taskInfo.related_temp_running_data.[N].related_temp_running_id
    integer    运行用例id。对应其他（如报告）接口的运行用例id（case_run_id）。
  taskInfo.related_temp_running_data.[N].temp_id
    integer    用例id
  taskInfo.related_temp_running_data.[N].temp_name
    string    用例名称
  taskInfo.related_temp_running_data.[N].content_method_url.[N]
    array<string>    请求信息，包括请求名称，方法，url信息
  taskInfo.related_temp_running_data.[N].related_temp_running_data.[N].content_method_url.[N]
    array<string>    请求信息，包括请求名称，方法，url信息
  taskInfo.related_temp_running_data.[N].related_temp_running_data.[N].crawler_status
    integer    请求运行状态（0：正常返回；1：解析失败； 2：比对失败； 3：响应超时；）
  taskInfo.related_temp_running_data.[N].related_temp_running_data.[N].related_temp_running_id
    integer    运行用例id。对应其他（如报告）接口的运行用例id（case_run_id）。
  taskInfo.related_temp_running_data.[N].related_temp_running_data.[N].task_run_info_id
    integer    运行任务id，即报告id。启动任务（更新任务状态或批量启停任务）接口，会返回运行任务id。
  taskInfo.related_temp_running_data.[N].related_temp_running_data.[N].temp_id
    integer    用例或者事务id
  taskInfo.related_temp_running_data.[N].related_temp_running_data.[N].temp_name
    string    用例或者事务名称
  taskInfo.related_temp_running_data.[N].related_temp_running_data.[N].temp_running_status
    integer    运行状态（9：表示等待运行；0：表示运行中；2：表示结束；3：异常中止；4：用户主动终止（完成状态）；5：用户主动终止（终止中状态））
  taskInfo.run_status
    integer    任务运行状态（9：等待运行；0：运行中；1：暂停；2：结束； 3：异常中止；4：用户主动终止（完成状态）；5：用户主动终止）
  taskInfo.update_time
    string    任务更新时间
  taskInfo.parallel
    boolean    任务间用例是否并行执行
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "message": "success",
  "taskInfo": {
    "bench_concurrent": 100,
    "case_list": [
      {
        "case_id": 18393,
        "case_type": 0,
        "contents": [
          {
            "conditions": null,
            "content": [
              {
                "content": {
                  "body_type": 0,
                  "bodys": [],
                  "check_end_length": null,
                  "check_end_str": null,
                  "check_end_type": null,
                  "connect_timeout": 5000,
                  "connect_type": 1,
                  "headers": [
                    {
                      "key": "Content-Type",
                      "value": "application/json"
                    }
                  ],
                  "http_version": "HTTP/1.1",
                  "method": "GET",
                  "name": "Msg-33419",
                  "protocol_type": 2,
                  "return_timeout": 5000,
                  "return_timeout_param": null,
                  "url": "https://www.domain-example.com"
                },
                "content_type": 2
              }
            ],
            "content_id": 0,
            "data": null,
            "data_type": 0,
            "index": 0,
            "is_disabled": false,
            "selected_temp_name": ""
          }
        ],
        "for_loop_params": [],
        "increase_setting": [],
        "name": "case",
        "sort": 1,
        "stages": [
          {
            "count": 1,
            "current_tps": 1,
            "current_user_num": 10,
            "end_time": 0,
            "issue_num": 10,
            "loop_count": 2,
            "max_duration": 30,
            "maximum": 3,
            "minimum": 1,
            "name": "Stage-pd44",
            "operate_mode": 0,
            "peak_load_kpis": {
              "average_response_time": {
                "comparison": "\u003c=",
                "value": 60000
              },
              "success_rate": {
                "comparison": "\u003e=",
                "value": 0
              }
            },
            "pressure_mode": 0,
            "ramp_up": 30,
            "start_time": 0,
            "step_duration": 30,
            "step_size": 1,
            "time": 60,
            "tps_value": 1,
            "voltage_regulating_mode": 0
          }
        ],
        "status": 1,
        "temp_id": 0
      }
    ],
    "create_time": "2022-09-20T14:23:42.87449+08:00",
    "description": "",
    "name": "task",
    "operate_mode": 2,
    "parallel": false,
    "project_id": 17543,
    "related_temp_running_data": [
      {
        "content_method_url": [
          "testRequest#GET#https://www.example.com"
        ],
        "crawler_status": 9,
        "related_temp_running_id": 93868,
        "task_run_info_id": 79515,
        "temp_id": 0,
        "temp_name": "testCase",
        "temp_running_status": 2
      }
    ],
    "run_status": 2,
    "update_time": "2022-09-20T14:23:43.579707+08:00"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
