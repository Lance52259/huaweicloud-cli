# 华为云命令行 HCloud cli用例自动化使用说明
## 拷贝hcloud
需要将hcloud拷贝到当前目录
## 配置
需要在cli_run.sh配置metadata_path(元数据路径)、AK、SK、project_id和region
## 执行
执行run_cli.sh时可以选择以下任一参数
<pre style="background-color: white">
* generate&#9;执行生成模板命令的用例
* cmdhelp&#9;执行help命令的用例
* configure&#9;执行系统命令configure的用例
* all&#9;&#9;执行生成模板命令的用例、help命令的用例、系统命令configure的用例，ecs服务的用例。后续新增服务的用例需要添加到这里。
</pre>