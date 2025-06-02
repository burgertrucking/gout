#! /bin/sh

build_args="-o gout.out"
run_args="."

build_or_run()
{
  local cmd=$1
  shift
  go $cmd -tags opengl21,x11 $@
} 

clean()
{
  rm gout.out
}

help()
{
  echo "Usage: build.sh [args]
  -h  displays this message
  -b  builds the program, outputting as ./gout.out
  -r  runs the program
  -c  cleans the build directory (removes executables)"
}

if [ "$#" -eq 0 ];
then
  help
else
  while getopts "hbrc" opt;
  do
    case $opt in
      h|\?) help ;;
      b) build_or_run build $build_args ;;
      r) build_or_run run $run_args ;;
      c) clean ;;
    esac
  done
fi
