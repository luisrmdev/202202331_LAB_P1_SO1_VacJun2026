#include <linux/module.h>
#include <linux/proc_fs.h>
#include <linux/seq_file.h>
#include <linux/sched/signal.h>
#include <linux/sysinfo.h>
#include <linux/mm.h>

MODULE_LICENSE("GPL");
MODULE_AUTHOR("Luis Ramirez");
MODULE_DESCRIPTION("Modulo de telemetria de contenedores");

#define PROC_NAME "continfo_pr1_so1_202202331"

static int escribir_datos(struct seq_file *m, void *v) {
    struct task_struct *task;
    struct sysinfo si;
    long ram_total, ram_libre, ram_usada;
    si_meminfo(&si);
    ram_total = (si.totalram * si.mem_unit) / (1024 * 1024);
    ram_libre = (si.freeram * si.mem_unit) / (1024 * 1024);
    ram_usada = ram_total - ram_libre;
    seq_printf(m, "Información de memoria RAM:\n");
    seq_printf(m, "RAM Total: %ld MB\n", ram_total);
    seq_printf(m, "RAM Libre: %ld MB\n", ram_libre);
    seq_printf(m, "RAM Usada: %ld MB\n\n", ram_usada);

    unsigned long ram_total_kb = (si.totalram * si.mem_unit) / 1024;
    seq_printf(m, "Información de procesos:\n");
    seq_printf(m,"PID | Nombre | CmdLine | VSZ | RSS | RAM | CPU\n");
    for_each_process(task) {
        if (task->mm) {
            unsigned long vsz = task->mm->total_vm * 4;
            unsigned long rss = get_mm_rss(task->mm) *4;
            unsigned long porc_mem_ram = (rss * 100) / ram_total_kb;
            unsigned long uso_cpu = task->utime + task->stime;
            char cmdline[256];
            int res;
            unsigned long argStart = task->mm->arg_start;
            unsigned long argEnd = task->mm->arg_end;
            unsigned long argLen = argEnd - argStart;
            memset(cmdline, 0, sizeof(cmdline));
            if (argLen > 0) {
                if (argLen > 255) argLen = 255;
                res = access_process_vm(task, argStart, cmdline, argLen, 0);
                if (res > 0) {
                    for (int i = 0; i < res - 1; i++) {
                        if (cmdline[i] == '\0') {
                            cmdline[i] = ' ';
                        }
                    }
                }
                else {
                    strcpy(cmdline, "[Error al leer cmdline]");
                }                
            }
            else {
                strcpy(cmdline, "[Sin comando en cmdline]");
            }
            seq_printf(m, "%d,%s,%s,%lu,%lu,%lu,%lu\n", 
                task->pid, task->comm, cmdline, vsz, rss, porc_mem_ram, uso_cpu);
        }
    }
    return 0;
}

static int al_abrir(struct inode *inode, struct file *file) {
    return single_open(file, escribir_datos, NULL);
}

static const struct proc_ops operaciones = {
    .proc_open = al_abrir,
    .proc_read = seq_read,
    .proc_lseek = seq_lseek,
    .proc_release = single_release,
};

static int __init cargar_modulo(void) {
    proc_create(PROC_NAME, 0, NULL, &operaciones);
    printk(KERN_INFO "Módulo cargado: Archivo /proc/%s creado.\n", PROC_NAME);
    return 0;
}

static void __exit descargar_modulo(void) {
    remove_proc_entry(PROC_NAME, NULL);
    printk(KERN_INFO "Módulo descargado: Archivo /proc/%s eliminado.\n", PROC_NAME);
}

module_init(cargar_modulo);
module_exit(descargar_modulo);