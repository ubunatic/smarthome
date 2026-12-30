#!/bin/sh
# Full-screen colour animation, a stand-in for a terminal game such as Doom.
# Prints 300 frames at up to 30 frames per second.
awk -v rows="$(($(stty size | cut -d" " -f1) - 2))" -v cols="$(stty size | cut -d" " -f2)" 'BEGIN {
    for (f = 0; f < 300; f++) {
        s = "\033[H"
        for (y = 0; y < rows; y++) {
            for (x = 0; x < cols; x++)
                s = s sprintf("\033[38;5;%d;48;5;%dm▀", 16 + (x + y + f) % 216, 16 + (x * 2 + y + f) % 216)
            s = s "\033[0m\n"
        }
        printf "%s", s
        fflush()
        system("sleep 0.033")
    }
}'
